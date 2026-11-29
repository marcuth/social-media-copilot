// Command social-media-copilot-mcp serves the app's data to MCP clients over
// stdio. It works on the same database as the desktop app, open or closed.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/marcuth/social-media-copilot/internal/db"
	"github.com/marcuth/social-media-copilot/internal/mcpserver"
)

// version is set by the release build through -ldflags "-X main.version=...".
var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "mostra a versão e sai")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}
	// stdout carries the protocol; log writes to stderr.
	log.SetPrefix("social-media-copilot-mcp: ")

	path, err := db.DefaultPath()
	if err != nil {
		log.Fatal(err)
	}
	conn, err := mcpserver.OpenDatabase(path)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	if err := mcpserver.New(conn, version).Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Print(err)
	}
}
