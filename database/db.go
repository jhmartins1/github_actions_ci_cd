
package database

import (
	"log"

	"github.com/guilhermeonrails/api-go-gin/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	DB  *gorm.DB
	err error
)

func ConectaComBancoDeDados() {
	stringDeConexao := "host=postgres user=root password=root dbname=root port=5432 sslmode=disable"

	DB, err = gorm.Open(postgres.Open(stringDeConexao), &gorm.Config{})
	if err != nil {
		log.Fatalf("Erro ao conectar com banco de dados: %v", err)
	}

	err = DB.AutoMigrate(&models.Aluno{})
	if err != nil {
		log.Fatalf("Erro ao executar migrations: %v", err)
	}

	log.Println("Banco de dados conectado com sucesso!")
}
