
package main
import "fmt"

func main() {

	var num int = 1;
   	name := "Willy Wonka"
    fmt.Println("Hello,", name)
	fmt.Println(num)

	var size, err = describeSize(120)

    if err != nil {
        fmt.Println("Error:", err)
        return
    }

    fmt.Println(size)

}

func describeSize(bytes int) (string, error) {
    if bytes < 0 {
        return "", fmt.Errorf("size cannot be negative (%d)", bytes)
    }

    return fmt.Sprintf("%d bytes", bytes), nil
}
