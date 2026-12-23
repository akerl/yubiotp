// yubiotp handles requests for Yubikey OTPs
package main

import (
	"fmt"
	"os"

	"github.com/akerl/yubiotp/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
