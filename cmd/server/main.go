package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"go-messenger/internal/db"
	grpchandler "go-messenger/internal/network/grpc"
	httphandler "go-messenger/internal/network/http"
	"go-messenger/internal/network/tcp"
	"go-messenger/internal/network/udp"
	"go-messenger/internal/network/ws"

	"google.golang.org/grpc"
)

func main() {
	// Load .env.local file (ignore error if file doesn't exist)
	_ = godotenv.Load(".env.local")
	// Also try loading .env as fallback
	_ = godotenv.Load(".env")
	// Parse flags
	webFlag := flag.Bool("web", false, "Serve static files from web/static at /")
	flag.Parse()

	// Initialize database
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "messenger.db"
	}

	database, err := db.InitDB(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()
	log.Println("Database initialized successfully")

	// Initialize WebSocket server
	wsServer, err := ws.NewServer(database)
	if err != nil {
		log.Fatalf("Failed to initialize WebSocket server: %v", err)
	}

	// Start WebSocket server's main loop
	go wsServer.Run()
	log.Println("WebSocket server manager started")

	// Initialize HTTP server
	httpServer, err := httphandler.NewServer(database)
	if err != nil {
		log.Fatalf("Failed to initialize HTTP server: %v", err)
	}

	// Setup HTTP router
	router := httphandler.SetupRouter(httpServer)

	// Add WebSocket endpoint to HTTP router
	router.GET("/ws", func(c *gin.Context) {
		wsServer.HandleWebSocket(c.Writer, c.Request)
	})

	// Serve static files if -web flag is set (must be last to avoid route conflicts)
	if *webFlag {
		// Serve static assets (CSS, JS) from root
		router.StaticFile("/styles.css", "./web/static/styles.css")
		router.StaticFile("/app.js", "./web/static/app.js")
		// Serve index.html for root and all other routes (SPA fallback)
		router.StaticFile("/", "./web/static/index.html")
		router.NoRoute(func(c *gin.Context) {
			c.File("./web/static/index.html")
		})
		log.Println("Static file serving enabled at /")
	}

	// Start HTTP server on port 8080
	go func() {
		log.Println("HTTP server starting on :8080")
		if err := http.ListenAndServe(":8080", router); err != nil {
			log.Fatalf("HTTP server failed: %v", err)
		}
	}()

	// Start WebSocket server on port 9093 (separate HTTP server for WebSocket)
	go func() {
		wsRouter := http.NewServeMux()
		wsRouter.HandleFunc("/ws", wsServer.HandleWebSocket)
		log.Println("WebSocket server starting on :9093")
		if err := http.ListenAndServe(":9093", wsRouter); err != nil {
			log.Fatalf("WebSocket server failed: %v", err)
		}
	}()

	// Initialize and start UDP server on port 9091
	udpServer := udp.NewServer("9091", wsServer.BroadcastTypingIndicator)
	go func() {
		log.Println("UDP server starting on :9091")
		if err := udpServer.Start(); err != nil {
			log.Fatalf("UDP server failed: %v", err)
		}
	}()

	// Initialize and start TCP admin console on port 9092
	tcpServer := tcp.NewServer("9092", wsServer)
	go func() {
		log.Println("TCP admin console starting on :9092")
		if err := tcpServer.Start(); err != nil {
			log.Fatalf("TCP admin console failed: %v", err)
		}
	}()

	// Initialize and start gRPC server on port 50051
	go func() {
		lis, err := net.Listen("tcp", ":50051")
		if err != nil {
			log.Fatalf("Failed to listen on port 50051: %v", err)
		}

		grpcServer := grpc.NewServer()
		if err := grpchandler.RegisterIdentityService(grpcServer); err != nil {
			log.Fatalf("Failed to register gRPC service: %v", err)
		}

		log.Println("gRPC server starting on :50051")
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("gRPC server failed: %v", err)
		}
	}()

	log.Println("All servers started successfully")
	log.Println("HTTP API: http://localhost:8080")
	log.Println("WebSocket: ws://localhost:9093/ws?token=<jwt_token>")
	log.Println("UDP Typing Indicator: localhost:9091")
	log.Println("TCP Admin Console: telnet localhost 9092")
	log.Println("gRPC: localhost:50051")

	// Wait for interrupt signal to gracefully shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down servers...")
}

