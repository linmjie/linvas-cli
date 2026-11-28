/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/linmjie/linvas-cli/account"
	"github.com/linmjie/linvas-cli/cmd"
)

func main() {
	defer func() {
		err := account.Serialize()
		if err != nil {
			log.Fatal(err)
		}
	}()

	err := account.Deserialize()
	if errors.Is(err, os.ErrNotExist) {
		fmt.Printf("%v; please create one using 'linvas account create'\n", err)
	} else if err != nil {
		log.Fatal(err)
	}

	cmd.Execute()
}
