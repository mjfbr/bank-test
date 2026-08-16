package starkbank

import (
	"fmt"
	"os"

	"github.com/starkinfra/core-go/starkcore/user/project"
	"github.com/starkinfra/core-go/starkcore/user/user"
)

// NewProjectUser lê a chave privada do disco e monta o project user
// exigido pelas funções do SDK.
func NewProjectUser(environment, projectID, privateKeyPath string) (user.User, error) {
	keyBytes, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("ler chave privada: %w", err)
	}
	return project.Project{
		Environment: environment, // "sandbox" ou "production"
		Id:          projectID,
		PrivateKey:  string(keyBytes),
	}, nil
}
