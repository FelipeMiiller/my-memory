package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/FelipeMiiller/my-memory/internal/auth"
	"github.com/FelipeMiiller/my-memory/internal/memorydb"
	"github.com/google/uuid"
)

// runHashPassword reads password from stdin, prints Argon2id hash.
func runHashPassword() error {
	b, err := io.ReadAll(os.Stdin)
	if err != nil {
		return err
	}
	hash, err := auth.HashPassword(strings.TrimRight(string(b), "\r\n"))
	if err != nil {
		return err
	}
	fmt.Println(hash)
	return nil
}

// runToken: mem token create <actor> <read|propose> | list | revoke <id>
func runToken(args []string) error {
	ctx := context.Background()
	db, err := memorydb.Open(ctx)
	if err != nil {
		return err
	}
	if db == nil {
		return fmt.Errorf("DATABASE_URL required")
	}
	defer db.Close()
	if err := memorydb.Migrate(ctx, db); err != nil {
		return err
	}
	if len(args) == 0 {
		return fmt.Errorf("usage: mem token create|list|revoke")
	}
	switch args[0] {
	case "create":
		if len(args) != 3 || (args[2] != "read" && args[2] != "propose") {
			return fmt.Errorf("usage: mem token create <actor> <read|propose>")
		}
		raw := make([]byte, 32)
		if _, err := rand.Read(raw); err != nil {
			return err
		}
		token := "mm_" + base64.RawURLEncoding.EncodeToString(raw)
		sum := sha256.Sum256([]byte(token))
		id := uuid.NewString()
		_, err := db.ExecContext(ctx, `INSERT INTO mcp_tokens(id,actor,scope,token_hash,token_prefix)
			VALUES($1,$2,$3,$4,$5)`, id, args[1], args[2], hex.EncodeToString(sum[:]), token[:11])
		if err != nil {
			return err
		}
		fmt.Printf("id=%s actor=%s scope=%s\ntoken=%s\n", id, args[1], args[2], token)
		return nil
	case "list":
		rows, err := db.QueryContext(ctx, `SELECT id,actor,scope,token_prefix,created_at,revoked_at FROM mcp_tokens ORDER BY created_at`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, actor, scope, prefix string
			var created, revoked any
			if err := rows.Scan(&id, &actor, &scope, &prefix, &created, &revoked); err != nil {
				return err
			}
			fmt.Printf("%s %s %s %s revoked=%v\n", id, actor, scope, prefix, revoked != nil)
		}
		return rows.Err()
	case "revoke":
		if len(args) != 2 {
			return fmt.Errorf("usage: mem token revoke <id>")
		}
		_, err := db.ExecContext(ctx, `UPDATE mcp_tokens SET revoked_at=now() WHERE id=$1 AND revoked_at IS NULL`, args[1])
		return err
	}
	return fmt.Errorf("unknown token command %q", args[0])
}
