package main
import ("bufio";"fmt";"os";"os/exec";"sort";"strings")
func main() {
	repo := "."
	if len(os.Args) > 1 { repo = os.Args[1] }
	cmd := exec.Command("git", "ls-files"); cmd.Dir = repo
	out, _ := cmd.Output()
	files := strings.Split(strings.TrimSpace(string(out)), "\n")
	authorLines := make(map[string]int)
	authorFiles := make(map[string]map[string]bool)
	totalLines := 0
	for _, file := range files {
		if len(file) == 0 { continue }
		cmd := exec.Command("git", "blame", "--line-porcelain", file)
		cmd.Dir = repo
		data, err := cmd.Output()
		if err != nil { continue }
		var author string
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "author ") { author = line[7:] }
			if strings.HasPrefix(line, "\t") && author != "" {
				authorLines[author]++
				if authorFiles[author] == nil { authorFiles[author] = make(map[string]bool) }
				authorFiles[author][file] = true
				totalLines++
				author = ""
			}
		}
	}
	type stat struct{ name string; lines, files int }
	var stats []stat
	for n, l := range authorLines { stats = append(stats, stat{n, l, len(authorFiles[n])}) }
	sort.Slice(stats, func(i, j int) bool { return stats[i].lines > stats[j].lines })
	fmt.Println(`[`)
	for i, s := range stats {
		if i > 0 { fmt.Println(",") }
		fmt.Printf(`{"author":"%s","lines":%d,"files":%d,"pct":%.1f}`, s.name, s.lines, s.files, float64(s.lines)*100.0/float64(totalLines))
	}
	fmt.Println(`]`)
}
