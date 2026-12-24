package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"

	"github.com/shtmthw/ponnoKhoj/internal/auth"
	"github.com/shtmthw/ponnoKhoj/internal/domain"
	"github.com/shtmthw/ponnoKhoj/internal/store"
)

const adminUsage = "usage: ponnokhoj admin create --email EMAIL [--name NAME]   (the password is asked for, or read from standard input)"

// cmdAdmin creates admin accounts. There is no way to become an admin
// through the site; an operator with database access runs this.
func cmdAdmin(ctx context.Context, args []string, stdin *os.File, stdout io.Writer) error {
	if len(args) < 1 || args[0] != "create" {
		return errors.New(adminUsage)
	}
	fs := flag.NewFlagSet("admin create", flag.ContinueOnError)
	email := fs.String("email", "", "the admin's email address")
	name := fs.String("name", "Admin", "display name of a new account")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if *email == "" || fs.NArg() > 0 {
		return errors.New(adminUsage)
	}
	dbURL, err := databaseURL()
	if err != nil {
		return err
	}
	password, err := readPassword(stdin, stdout)
	if err != nil {
		return err
	}
	st, err := store.Open(ctx, dbURL, 2)
	if err != nil {
		return err
	}
	defer st.Close()
	svc, err := auth.NewService(st, auth.Config{})
	if err != nil {
		return err
	}
	return createAdmin(ctx, svc, *email, password, *name, stdout)
}

// createAdmin makes a new admin account, or turns an existing account into
// an admin with this password and signs it out everywhere.
func createAdmin(ctx context.Context, svc *auth.Service, email, password, name string, stdout io.Writer) error {
	u, err := svc.CreateUser(ctx, email, password, name, domain.RoleAdmin, false)
	switch {
	case errors.Is(err, auth.ErrEmailTaken):
		if u, err = svc.SetPassword(ctx, email, password, domain.RoleAdmin); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(stdout, "%s is an admin with the new password; its old sessions are signed out\n", u.Email)
	case err != nil:
		return err
	default:
		_, _ = fmt.Fprintf(stdout, "admin account %s created\n", u.Email)
	}
	_, _ = fmt.Fprintln(stdout, "sign in at /admin/login")
	return nil
}

// readPassword asks for the password twice without echo on a terminal, and
// otherwise reads one line. It is never taken as an argument: those show up
// in shell history and process lists.
func readPassword(stdin *os.File, stdout io.Writer) (string, error) {
	fd := int(stdin.Fd())
	if !term.IsTerminal(fd) {
		line, err := bufio.NewReader(io.LimitReader(stdin, 4096)).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return "", fmt.Errorf("read password: %w", err)
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	ask := func(prompt string) (string, error) {
		_, _ = fmt.Fprint(stdout, prompt)
		raw, err := term.ReadPassword(fd)
		_, _ = fmt.Fprintln(stdout)
		if err != nil {
			return "", fmt.Errorf("read password: %w", err)
		}
		return string(raw), nil
	}
	first, err := ask("Password (at least 10 characters): ")
	if err != nil {
		return "", err
	}
	again, err := ask("Again: ")
	if err != nil {
		return "", err
	}
	if first != again {
		return "", errors.New("the two passwords differ")
	}
	return first, nil
}
