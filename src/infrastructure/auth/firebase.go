package infrastructure

import (
	"context"
	"errors"
	"fmt"

	config "tandem-api/src/common/config"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"
)

func NewFirebaseAuthClient(cfg *config.Config) (*auth.Client, error) {
	fb := cfg.Firebase
	if fb == nil || fb.ProjectID == "" {
		return nil, errors.New("firebase: falta FIREBASE_PROJECT_ID")
	}

	opts := make([]option.ClientOption, 0, 1)
	switch {
	case fb.CredentialsJSON != "":
		opts = append(opts, option.WithCredentialsJSON([]byte(fb.CredentialsJSON)))
	case fb.CredentialsFile != "":
		opts = append(opts, option.WithCredentialsFile(fb.CredentialsFile))
	}

	ctx := context.Background()
	app, err := firebase.NewApp(ctx, &firebase.Config{ProjectID: fb.ProjectID}, opts...)
	if err != nil {
		return nil, fmt.Errorf("firebase: no se pudo inicializar la app: %w", err)
	}

	client, err := app.Auth(ctx)
	if err != nil {
		return nil, fmt.Errorf("firebase: no se pudo crear el cliente de auth: %w", err)
	}

	return client, nil
}
