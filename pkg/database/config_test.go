package database

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDBConfig_DSN(t *testing.T) {
	cfg := DBConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "user",
		Password: "pass",
		Name:     "mydb",
		SSLMode:  "disable",
	}
	expected := "host=localhost port=5432 user=user password=pass dbname=mydb sslmode=disable"
	assert.Equal(t, expected, cfg.DSN())
}
