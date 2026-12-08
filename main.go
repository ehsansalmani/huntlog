package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const dataFileName = "data.json"

type Session struct {
	Start time.Time  `json:"start"`
	End   *time.Time `json:"end,omitempty"`
}

type Project struct {
	Name        string     `json:"name"`
	CreatedAt   time.Time  `json:"created_at"`
	Completed   bool       `json:"completed"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	Sessions    []Session  `json:"sessions"`
}

type Data struct {
	Projects      []Project `json:"projects"`
	ActiveProject string    `json:"active_project,omitempty"`
	ActiveStart   time.Time `json:"active_start,omitempty"`
}

func getDataPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Error finding home directory:", err)
		os.Exit(1)
	}
	dir := filepath.Join(home, ".huntlog")
	os.MkdirAll(dir, 0755)
	return filepath.Join(dir, dataFileName)
}

func loadData() Data {
	path := getDataPath()
	data := Data{}

	file, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return data
		}
		fmt.Println("Error reading data:", err)
		os.Exit(1)
	}

	if err := json.Unmarshal(file, &data); err != nil {
		fmt.Println("Error parsing data:", err)
		os.Exit(1)
	}
	return data
}

func saveData(data Data) {
	path := getDataPath()
	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		fmt.Println("Error encoding data:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(path, bytes, 0644); err != nil {
		fmt.Println("Error saving data:", err)
		os.Exit(1)
	}
}

func findProject(data *Data, name string) *Project {
	for i := range data.Projects {
		if strings.EqualFold(data.Projects[i].Name, name) {
			return &data.Projects[i]
		}
	}
	return nil
}

func formatDuration(d time.Duration) string {
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}

func cmdStart(name string) {
	data := loadData()

	if data.ActiveProject != "" {
		fmt.Printf("You already have an active session on: %s\n", data.ActiveProject)
		fmt.Println("Please stop it first with: huntlog stop")
		return
	}

	p := findProject(&data, name)
	if p == nil {
		newProject := Project{
			Name:      name,
			CreatedAt: time.Now(),
			Sessions:  []Session{},
		}
		data.Projects = append(data.Projects, newProject)
		p = &data.Projects[len(data.Projects)-1]
		fmt.Printf("Created new project: %s\n", name)
	}

	data.ActiveProject = name
	data.ActiveStart = time.Now()
	saveData(data)

	fmt.Printf("▶ Started session on [%s] at %s\n", name, data.ActiveStart.Format("15:04"))
}

func cmdStop() {
	data := loadData()

	if data.ActiveProject == "" {
		fmt.Println("No active session.")
		return
	}

	p := findProject(&data, data.ActiveProject)
	if p == nil {
		fmt.Println("Error: active project not found.")
		return
	}

	end := time.Now()
	session := Session{
		Start: data.ActiveStart,
		End:   &end,
	}
	p.Sessions = append(p.Sessions, session)

	duration := end.Sub(data.ActiveStart)
	fmt.Printf("■ Stopped session on [%s]\n", data.ActiveProject)
	fmt.Printf("  Duration: %s\n", formatDuration(duration))

	data.ActiveProject = ""
	data.ActiveStart = time.Time{}
	saveData(data)
}

func cmdStatus() {
	data := loadData()

	if data.ActiveProject == "" {
		fmt.Println("No active session.")
		return
	}

	duration := time.Since(data.ActiveStart)
	fmt.Printf("● Active session: [%s]\n", data.ActiveProject)
	fmt.Printf("  Started at: %s\n", data.ActiveStart.Format("15:04"))
	fmt.Printf("  Running for: %s\n", formatDuration(duration))
}

func cmdList() {
	data := loadData()

	if len(data.Projects) == 0 {
		fmt.Println("No projects yet.")
		return
	}

	// Sort by creation date (newest first)
	sort.Slice(data.Projects, func(i, j int) bool {
		return data.Projects[i].CreatedAt.After(data.Projects[j].CreatedAt)
	})

	fmt.Println("────────────────────────────────────────────────")
	fmt.Printf("%-25s %-12s %-12s %s\n", "PROJECT", "TOTAL TIME", "STATUS", "CREATED")
	fmt.Println("────────────────────────────────────────────────")

	for _, p := range data.Projects {
		var total time.Duration
		for _, s := range p.Sessions {
			if s.End != nil {
				total += s.End.Sub(s.Start)
			}
		}

		// Add current session if active
		if data.ActiveProject == p.Name {
			total += time.Since(data.ActiveStart)
		}

		status := "In Progress"
		if p.Completed {
			status = "Completed"
		}

		fmt.Printf("%-25s %-12s %-12s %s\n",
			p.Name,
			formatDuration(total),
			status,
			p.CreatedAt.Format("2006-01-02"),
		)
	}
	fmt.Println("────────────────────────────────────────────────")
}

func cmdComplete(name string) {
	data := loadData()
	p := findProject(&data, name)

	if p == nil {
		fmt.Printf("Project [%s] not found.\n", name)
		return
	}

	if p.Completed {
		fmt.Printf("Project [%s] is already completed.\n", name)
		return
	}

	now := time.Now()
	p.Completed = true
	p.CompletedAt = &now
	saveData(data)

	fmt.Printf("✓ Project [%s] marked as completed.\n", name)
}

func cmdReport() {
	data := loadData()

	if len(data.Projects) == 0 {
		fmt.Println("No projects to report.")
		return
	}

	fmt.Println("\n📊 Huntlog Summary Report")
	fmt.Println("========================")

	var totalAll time.Duration
	completedCount := 0

	for _, p := range data.Projects {
		var total time.Duration
		for _, s := range p.Sessions {
			if s.End != nil {
				total += s.End.Sub(s.Start)
			}
		}
		if data.ActiveProject == p.Name {
			total += time.Since(data.ActiveStart)
		}
		totalAll += total

		if p.Completed {
			completedCount++
		}

		status := "In Progress"
		if p.Completed {
			status = "Completed"
		}

		fmt.Printf("\n• %s\n", p.Name)
		fmt.Printf("  Time spent : %s\n", formatDuration(total))
		fmt.Printf("  Status     : %s\n", status)
		fmt.Printf("  Sessions   : %d\n", len(p.Sessions))
	}

	fmt.Println("\n────────────────────────────")
	fmt.Printf("Total projects : %d\n", len(data.Projects))
	fmt.Printf("Completed      : %d\n", completedCount)
	fmt.Printf("Total time     : %s\n", formatDuration(totalAll))
	fmt.Println("========================\n")
}

func printHelp() {
	fmt.Println(`
huntlog - Simple time tracker for bug bounty & pentest projects

Usage:
  huntlog start <project>     Start working on a project
  huntlog stop                Stop the current session
  huntlog status              Show current active session
  huntlog list                List all projects with total time
  huntlog complete <project>  Mark a project as completed
  huntlog report              Show summary report
  huntlog help                Show this help
`)
}

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	cmd := os.Args[1]

	switch cmd {
	case "start":
		if len(os.Args) < 3 {
			fmt.Println("Please provide project name.")
			return
		}
		cmdStart(strings.Join(os.Args[2:], " "))
	case "stop":
		cmdStop()
	case "status":
		cmdStatus()
	case "list":
		cmdList()
	case "complete":
		if len(os.Args) < 3 {
			fmt.Println("Please provide project name.")
			return
		}
		cmdComplete(strings.Join(os.Args[2:], " "))
	case "report":
		cmdReport()
	case "help", "-h", "--help":
		printHelp()
	default:
		fmt.Println("Unknown command:", cmd)
		printHelp()
	}
}
