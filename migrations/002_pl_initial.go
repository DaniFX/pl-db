package migrations

import (
	"context"
	"log"

	"cloud.google.com/go/firestore"
)

func init() {
	// Nota: Assicurati di registrarla nel migratore principale
	// migrationFuncs = append(migrationFuncs, init002PL)
}

func init002PL(ctx context.Context, client *firestore.Client) error {
	log.Println("Running migration 002: Create PL collections")

	// Esempio: Creazione di un documento dummy per inizializzare le collezioni
	_, err := client.Collection("pl_products").Doc("_init").Set(ctx, map[string]interface{}{
		"initialized": true,
	})

	return err
}
