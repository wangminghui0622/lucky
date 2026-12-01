package main

import (
	"database/sql"
	"flag"
	"fmt"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	defaultDSN := os.Getenv("LUCKY_DB_DSN")
	if defaultDSN == "" {
		defaultDSN = "root:@tcp(127.0.0.1:3306)/?charset=utf8mb4&parseTime=true&multiStatements=true"
	}
	dsn := flag.String("dsn", defaultDSN, "MySQL DSN (or set LUCKY_DB_DSN)")
	query := flag.String("q", "", "SQL to execute")
	file := flag.String("f", "", "SQL file to execute")
	list := flag.Bool("list", false, "list databases")
	tables := flag.String("tables", "", "list tables in database")
	flag.Parse()

	db, err := sql.Open("mysql", *dsn)
	if err != nil {
		fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		fatal(err)
	}

	switch {
	case *list:
		rows, err := db.Query("SHOW DATABASES")
		if err != nil {
			fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				fatal(err)
			}
			fmt.Println(name)
		}
		if err := rows.Err(); err != nil {
			fatal(err)
		}
	case *tables != "":
		rows, err := db.Query("SHOW TABLES FROM `" + strings.ReplaceAll(*tables, "`", "``") + "`")
		if err != nil {
			fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				fatal(err)
			}
			fmt.Println(name)
		}
		if err := rows.Err(); err != nil {
			fatal(err)
		}
	default:
		stmt := *query
		if *file != "" {
			b, err := os.ReadFile(*file)
			if err != nil {
				fatal(err)
			}
			stmt = string(b)
		}
		if strings.TrimSpace(stmt) == "" {
			fatal(fmt.Errorf("nothing to execute: pass -q or -f"))
		}
		if isQuery(stmt) {
			rows, err := db.Query(stmt)
			if err != nil {
				fatal(err)
			}
			defer rows.Close()
			for {
				cols, err := rows.Columns()
				if err != nil {
					fatal(err)
				}
				fmt.Println(strings.Join(cols, "\t"))
				values := make([]any, len(cols))
				ptrs := make([]any, len(cols))
				for i := range values {
					ptrs[i] = &values[i]
				}
				for rows.Next() {
					if err := rows.Scan(ptrs...); err != nil {
						fatal(err)
					}
					parts := make([]string, len(cols))
					for i, v := range values {
						switch x := v.(type) {
						case nil:
							parts[i] = "NULL"
						case []byte:
							parts[i] = string(x)
						default:
							parts[i] = fmt.Sprint(x)
						}
					}
					fmt.Println(strings.Join(parts, "\t"))
				}
				if err := rows.Err(); err != nil {
					fatal(err)
				}
				if !rows.NextResultSet() {
					break
				}
				fmt.Println()
			}
			return
		}
		if _, err := db.Exec(stmt); err != nil {
			fatal(err)
		}
		fmt.Println("ok")
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func isQuery(stmt string) bool {
	s := strings.TrimSpace(stmt)
	for strings.HasPrefix(s, "--") || strings.HasPrefix(s, "/*") {
		if strings.HasPrefix(s, "--") {
			if i := strings.IndexByte(s, '\n'); i >= 0 {
				s = strings.TrimSpace(s[i+1:])
			} else {
				return false
			}
		} else {
			if i := strings.Index(s, "*/"); i >= 0 {
				s = strings.TrimSpace(s[i+2:])
			} else {
				return false
			}
		}
	}
	upper := strings.ToUpper(s)
	for _, prefix := range []string{"SELECT", "SHOW", "EXPLAIN", "DESCRIBE", "DESC", "WITH"} {
		if strings.HasPrefix(upper, prefix) {
			return true
		}
	}
	return false
}
