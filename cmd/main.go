// SPDX-FileCopyrightText: 2026 Alby Hernández <hola@achetronic.com>
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"log"
	"net/http"
	"time"

	"reddit-mcp/internal/globals"
	"reddit-mcp/internal/reddit"
	"reddit-mcp/internal/tools"

	"github.com/mark3labs/mcp-go/server"
)

func main() {
	// 0. Process the configuration
	appCtx, err := globals.NewApplicationContext()
	if err != nil {
		log.Fatalf("failed creating application context: %v", err.Error())
	}

	// 1. Initialize Reddit client
	userAgent := appCtx.Config.Reddit.UserAgent
	redditClient := reddit.NewClient(userAgent)

	// 2. Create MCP server
	mcpServer := server.NewMCPServer(
		appCtx.Config.Server.Name,
		appCtx.Config.Server.Version,
		server.WithToolCapabilities(true),
	)

	// 3. Register tools
	tm := tools.NewToolsManager(tools.ToolsManagerDependencies{
		AppCtx:       appCtx,
		McpServer:    mcpServer,
		RedditClient: redditClient,
	})
	tm.AddTools()

	// 4. Start transport
	switch appCtx.Config.Server.Transport.Type {
	case "http":
		httpServer := server.NewStreamableHTTPServer(mcpServer,
			server.WithHeartbeatInterval(30*time.Second),
			server.WithStateLess(false))

		mux := http.NewServeMux()
		mux.Handle("/mcp", httpServer)

		httpSrv := &http.Server{
			Addr:              appCtx.Config.Server.Transport.HTTP.Host,
			Handler:           mux,
			ReadHeaderTimeout: 10 * time.Second,
			IdleTimeout:       0,
		}

		appCtx.Logger.Info("starting StreamableHTTP server", "host", appCtx.Config.Server.Transport.HTTP.Host)
		if err := httpSrv.ListenAndServe(); err != nil {
			log.Fatal(err)
		}

	default:
		appCtx.Logger.Info("starting stdio server")
		if err := server.ServeStdio(mcpServer); err != nil {
			log.Fatal(err)
		}
	}
}
