package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/andrepester/rag-search-mcp/internal/rag"
)

type topKSearchService struct {
	fakeRAGService
	topK chan int
}

func (s *topKSearchService) SearchWithOptions(_ context.Context, options rag.SearchOptions) (rag.SearchResponse, error) {
	s.topK <- options.TopK
	return rag.SearchResponse{}, nil
}

func TestMCPSearchAcceptsWholeNumberTopK(t *testing.T) {
	svc := &topKSearchService{topK: make(chan int, 1)}
	logger := discardLogger()
	server := httptest.NewServer(newMux(newMCPHandler(svc, logger, nil), svc, logger, nil))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "top-k-test", Version: "1.0.0"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: server.URL + "/mcp", DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatalf("connect to MCP: %v", err)
	}
	defer session.Close()

	for _, literal := range []string{"3", "3.0", "3e0"} {
		t.Run(literal, func(t *testing.T) {
			result, err := session.CallTool(ctx, &mcp.CallToolParams{
				Name:      "search",
				Arguments: json.RawMessage(`{"query":"test","top_k":` + literal + `}`),
			})
			if err != nil {
				t.Fatalf("call search: %v", err)
			}
			if result.IsError {
				t.Fatalf("search returned a tool error: %v", result.Content)
			}
			select {
			case got := <-svc.topK:
				if got != 3 {
					t.Errorf("search TopK = %d, want 3", got)
				}
			default:
				t.Fatal("search did not reach the RAG service")
			}
		})
	}
}
