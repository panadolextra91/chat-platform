package grpc

import (
	"context"
	"os"

	"go-messenger/internal/service/auth"
	"go-messenger/pkg/protocol"

	"google.golang.org/grpc"
)

// IdentityServer implements the IdentityService gRPC server
type IdentityServer struct {
	protocol.UnimplementedIdentityServiceServer
	jwtService *auth.JWTService
}

// NewIdentityServer creates a new Identity gRPC server
func NewIdentityServer() (*IdentityServer, error) {
	secretKey := os.Getenv("JWT_SECRET_KEY")
	if secretKey == "" {
		secretKey = "default-secret-key-change-in-production"
	}

	jwtService := auth.NewJWTService(secretKey)

	return &IdentityServer{
		jwtService: jwtService,
	}, nil
}

// ValidateToken validates a JWT token and returns the user identity
func (s *IdentityServer) ValidateToken(ctx context.Context, req *protocol.TokenRequest) (*protocol.IdentityResponse, error) {
	if req.Token == "" {
		return &protocol.IdentityResponse{
			Valid: false,
			Error: "token is required",
		}, nil
	}

	claims, err := s.jwtService.ValidateToken(req.Token)
	if err != nil {
		return &protocol.IdentityResponse{
			Valid: false,
			Error: err.Error(),
		}, nil
	}

	return &protocol.IdentityResponse{
		UserId:   claims.UserID,
		Username: claims.Username,
		Valid:    true,
	}, nil
}

// RegisterService registers the IdentityService with the gRPC server
func RegisterIdentityService(s *grpc.Server) error {
	identityServer, err := NewIdentityServer()
	if err != nil {
		return err
	}

	protocol.RegisterIdentityServiceServer(s, identityServer)
	return nil
}

