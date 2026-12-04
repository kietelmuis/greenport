package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"gorm.io/gorm"
	"greenport/auth"
)

func addEditor(ctx context.Context, database *gorm.DB, args []string) error {
	if len(args) != 2 {
		return errors.New("usage: greenport add-editor <email> <organizer_id>  (password is read from stdin)")
	}

	organizerID, err := strconv.ParseInt(args[1], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid organizer_id: %w", err)
	}

	fmt.Fprint(os.Stderr, "password: ")
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}

	password := strings.TrimRight(line, "\r\n")

	return auth.CreateEditor(ctx, database, args[0], password, organizerID)
}
