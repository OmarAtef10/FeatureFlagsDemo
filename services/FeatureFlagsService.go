package services

import (
	"context"
	"log"

	fliptRpc "go.flipt.io/flipt/rpc/flipt"
	"go.flipt.io/flipt/rpc/flipt/evaluation"
	flipt "go.flipt.io/flipt/sdk/go"
	flipthttp "go.flipt.io/flipt/sdk/go/http"
)

type FeatureFlagService struct {
	client flipt.SDK
}

var FF *FeatureFlagService

func InitFeatureFlags() {
	transport := flipthttp.NewTransport("http://localhost:8080")
	FF = &FeatureFlagService{client: flipt.New(transport)}
	log.Println("Flipt initialized")

	flags, err := FF.client.Flipt().ListFlags(context.Background(), &fliptRpc.ListFlagRequest{
		NamespaceKey: "default",
	})
	if err != nil {
		log.Println("Flipt list flags error:", err)
	} else {
		log.Printf("Flipt flags: %v", flags.Flags)
	}
}

func (f *FeatureFlagService) IsEnabled(flagKey string) bool {
	resp, err := f.client.Evaluation().Boolean(context.Background(), &evaluation.EvaluationRequest{
		NamespaceKey: "default",
		FlagKey:      flagKey,
		EntityId:     "user",
	})
	if err != nil {
		log.Println("Flipt evaluation error:", err)
		return false
	}
	return resp.Enabled
}
