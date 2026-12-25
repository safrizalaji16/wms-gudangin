// Command create-owner creates the first OWNER of a new installation. It
// refuses to run once an active OWNER exists.
//
//	go run ./cmd/create-owner -name "Nama" -email nama@contoh.com
//
// The password is read from the terminal, or from standard input when piped.
package main

import (
	"backend/domain"
	"backend/dto"
	"backend/internal/config"
	"backend/internal/connection"
	"backend/internal/repository"
	"backend/internal/service"
	"backend/internal/util"
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"time"

	"golang.org/x/term"
)

func main() {
	log.SetFlags(0)
	name := flag.String("name", "", "nama lengkap")
	email := flag.String("email", "", "alamat email untuk login")
	flag.Parse()
	if err := run(*name, *email); err != nil {
		log.Fatal(err)
	}
}

func run(name string, email string) error {
	if name == "" || email == "" {
		flag.Usage()
		return errors.New("-name dan -email wajib diisi")
	}
	password, err := readPassword()
	if err != nil {
		return err
	}
	req := dto.CreateUserRequest{Name: name, Email: email, Password: password, RoleCode: domain.RoleOwner}
	if fails := util.Validate(req); len(fails) > 0 {
		messages := make([]string, 0, len(fails))
		for _, message := range fails {
			messages = append(messages, message)
		}
		slices.Sort(messages)
		return errors.New(strings.Join(messages, "\n"))
	}

	cnf, err := config.Load()
	if err != nil {
		return err
	}
	db, err := connection.Open(cnf.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	users := service.NewUser(repository.NewUser(db), repository.NewTransactionManager(db), service.NewAudit(repository.NewAudit(db)))
	owner, err := users.CreateFirstOwner(ctx, req)
	if err != nil {
		return err
	}
	fmt.Printf("OWNER %s berhasil dibuat.\n", owner.Email)
	return nil
}

func readPassword() (string, error) {
	stdin := int(os.Stdin.Fd())
	if !term.IsTerminal(stdin) {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if line == "" && err != nil {
			return "", fmt.Errorf("baca password: %w", err)
		}
		return strings.TrimRight(line, "\r\n"), nil
	}

	fmt.Print("Password: ")
	first, err := term.ReadPassword(stdin)
	fmt.Println()
	if err != nil {
		return "", err
	}
	fmt.Print("Ulangi password: ")
	second, err := term.ReadPassword(stdin)
	fmt.Println()
	if err != nil {
		return "", err
	}
	if string(first) != string(second) {
		return "", errors.New("password tidak sama")
	}
	return string(first), nil
}
