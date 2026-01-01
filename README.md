# Go VIES Client

This is a very simple VIES client written in Go.

### Usage

You can import the client and use the `ValidateVATNumber()` method. This method expects
the context, the country code and the VAT number.

When initialising the client, you need to specify a timeout.

Example:

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/xyzale/go-vies/pkg/client"
)

func main() {
	cl := client.NewClient(10 * time.Second)

	resp, err := cl.ValidateVATNumber(context.Background(), "PT", "0123456789")

	if err != nil {
		fmt.Println(err.Error())
	} else {
		fmt.Printf("%v", resp)
	}
}
```