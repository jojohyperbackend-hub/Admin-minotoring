package models

import (
	"admin-monitoring-db/config"
	"database/sql"
	"errors"
	"os"
	"strconv"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       int
	Username string
	Password string
}

func CreateUser(username, password string) error {
	var exists string
	err := config.DB.QueryRow("SELECT username FROM users WHERE username = ?", username).Scan(&exists)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if exists != "" {
		return errors.New("username sudah ada")
	}

	cost, _ := strconv.Atoi(os.Getenv("BCRYPT_COST"))
	if cost < 4 || cost > 31 {
		cost = 14
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return err
	}

	_, err = config.DB.Exec("INSERT INTO users(username, password) VALUES(?, ?)", username, string(hash))
	return err
}

func AuthenticateUser(username, password string) (bool, error) {
	var hashedPassword string
	err := config.DB.QueryRow("SELECT password FROM users WHERE username = ?", username).Scan(&hashedPassword)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		return false, nil
	}

	return true, nil
}
