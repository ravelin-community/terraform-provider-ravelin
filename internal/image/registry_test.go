package image

import (
	"context"
	"testing"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/stretchr/testify/require"
)

func TestIsGoogleRegistry(t *testing.T) {
	cases := map[string]bool{
		"europe-docker.pkg.dev": true,
		"gcr.io":                true,
		"eu.gcr.io":             true,
		"registry.hub.docker.com": false,
		"quay.io":               false,
		"127.0.0.1:5000":        false,
	}
	for host, want := range cases {
		if got := isGoogleRegistry(host); got != want {
			t.Errorf("isGoogleRegistry(%q) = %v, want %v", host, got, want)
		}
	}
}

func TestAuthForImageStaysAnonymousUnlessRequested(t *testing.T) {
	ctx := context.Background()

	auth, err := AuthForImage(ctx, "europe-docker.pkg.dev/ravelin-builds/dockerhub/library/redis:8.0.4", false)
	require.NoError(t, err)
	require.Equal(t, authn.Anonymous, auth)

	auth, err = AuthForImage(ctx, "registry.hub.docker.com/library/redis:8.0.4", true)
	require.NoError(t, err)
	require.Equal(t, authn.Anonymous, auth)
}
