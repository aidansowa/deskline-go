//go:build ignore
package main
import ("context"; "fmt"; "os"; deskline "github.com/aidansowa/deskline-go")
func main() {
 c := deskline.New("https://deskline.dev", os.Getenv("DESKLINE_SECRET_KEY"))
 page, err := c.ListCustomers(context.Background(), os.Getenv("DESKLINE_CONNECTION_ID"), deskline.ListOptions{Limit: 5})
 fmt.Println(page, err)
}
