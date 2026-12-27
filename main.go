package main
import ("bufio"; "encoding/json"; "fmt"; "os")
type Row struct { Status string `json:"status"` }
func main() {
	counts := map[string]int{}
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		var r Row
		if json.Unmarshal(sc.Bytes(), &r) == nil && r.Status != "" { counts[r.Status]++ }
	}
	fmt.Printf("total=%d up=%d down=%d\n", counts["UP"]+counts["DOWN"], counts["UP"], counts["DOWN"])
}