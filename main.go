package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const dataDir = "~/.config/pathManager"
const dataFile = "~/.config/pathManager/data.json"

// PathEntry 저장할 경로 항목 구조
type PathEntry struct {
	Alias string `json:"alias"`
	Path  string `json:"path"`
}

// DataFile 전체 데이터 파일 구조
type DataFile struct {
	Entries []PathEntry `json:"entries"`
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#00B399")).
			MarginLeft(2)

	hintColor = lipgloss.NewStyle().Foreground(lipgloss.Color("#888888"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF5555")).
			Bold(true)

	// 목록 컨테이너 스타일 (테두리 포함)
	listBorderStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.ThickBorder()).
			BorderForeground(lipgloss.Color("#444444")).
			Padding(1, 2).
			MarginTop(1)

	// 비선택 항목 스타일
	itemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#CCCCCC"))

	// 선택 항목 스타일
	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFD700")).
			Bold(true)

	// 명령어 힌트 스타일
	hintTextStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888")).
			Italic(true)
)

// 모델
type model struct {
	entries       []PathEntry
	cursor        int
	selectionMode bool // true when user selected a path and now choosing shell type
	shellCursor   int  // 0: cmd/PowerShell, 1: Git Bash
	quitted       bool
	width         int
	height        int
	err           error
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		if m.selectionMode {
			switch msg.String() {
			case "up", "k":
				if m.shellCursor > 0 {
					m.shellCursor--
				}
			case "down", "j":
				if m.shellCursor < 1 {
					m.shellCursor++
				}
			case "enter":
				if err := clipboard.WriteAll(m.getCdCommand()); err != nil {
					m.err = fmt.Errorf("클립보드 복사 실패: %v", err)
					return m, nil
				}
				m.quitted = true
				return m, tea.Quit
			case "q", "ctrl+c", "esc":
				m.quitted = true
				return m, tea.Quit
			}
		} else {
			switch msg.String() {
			case "up", "k":
				if m.cursor > 0 {
					m.cursor--
				}
			case "down", "j":
				if m.cursor < len(m.entries)-1 {
					m.cursor++
				}
			case "enter":
				if len(m.entries) > 0 {
					m.selectionMode = true
					m.shellCursor = 0
				}
			case "q", "ctrl+c", "esc":
				m.quitted = true
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

func (m model) View() string {
	var b strings.Builder

	if m.selectionMode {
		entry := m.entries[m.cursor]

		b.WriteString(titleStyle.Render("클립보드에 복사할 셸 선택") + "\n\n")
		b.WriteString(fmt.Sprintf("  경로: %s\n\n", entry.Path))

		shells := []string{
			"cmd / PowerShell  →  cd " + entry.Path,
			"Git Bash          →  cd " + toGitBashPath(entry.Path),
		}

		for i, s := range shells {
			if i == m.shellCursor {
				b.WriteString("▸ " + selectedStyle.Render(s) + "\n")
			} else {
				b.WriteString("  " + itemStyle.Render(s) + "\n")
			}
		}
		b.WriteString("\n")
		b.WriteString(hintTextStyle.Render("↑↓ 선택 | Enter 복사 | q 취소") + "\n")
		return b.String()
	}

	b.WriteString(titleStyle.Render("PathManager") + "\n\n")

	if m.err != nil {
		b.WriteString(errorStyle.Render("에러: " + m.err.Error()) + "\n\n")
		return b.String()
	}

	if len(m.entries) == 0 {
		b.WriteString(hintColor.Render("저장된 경로가 없습니다.\n") + "\n")
		b.WriteString(hintColor.Render("pm add \"별칭\" 명령어로 경로를 추가하세요\n\n"))
	} else {
		b.WriteString(hintTextStyle.Render("↑↓ 이동 | Enter 선택 | q 종료") + "\n\n")

		// 목록 항목들을 하나의 문자열로 쌓음
		var listContent strings.Builder
		for i, entry := range m.entries {
			if i == m.cursor {
				listContent.WriteString("▸ " + selectedStyle.Render(fmt.Sprintf("%s  →  %s", entry.Alias, entry.Path)) + "\n")
			} else {
				listContent.WriteString("  " + itemStyle.Render(fmt.Sprintf("%s  →  %s", entry.Alias, entry.Path)) + "\n")
			}
		}

		// 테두리 있는 컨테이너로 감싸서 표시
		b.WriteString(listBorderStyle.Render(listContent.String()))
		b.WriteString("\n")
	}

	return b.String()
}

// gitbash 경로로 변환: D:\abc\def → /d/abc/def
func toGitBashPath(p string) string {
	// 절대 경로인 경우에만 변환
	if len(p) < 2 || p[1] != ':' {
		return p
	}

	// Windows 경로 구분자를 Unix 구분자로 변환
	p = filepath.ToSlash(p)

	// 대문자 드라이브를 소문자로
	drive := strings.ToLower(string(p[0]))

	// D:\abc\def → /d/abc/def
	return "/" + drive + p[2:]
}

func (m model) getCdCommand() string {
	if len(m.entries) == 0 || m.cursor >= len(m.entries) {
		return ""
	}

	entry := m.entries[m.cursor]

	if m.shellCursor == 0 {
		return "cd " + entry.Path
	}
	return "cd " + toGitBashPath(entry.Path)
}

func getDataPath() string {
	path := dataFile
	if strings.HasPrefix(path, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "."
		}
		path = filepath.Join(home, path[2:])
	}
	return path
}

func getDataDirPath() string {
	path := dataDir
	if strings.HasPrefix(path, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "."
		}
		path = filepath.Join(home, path[2:])
	}
	return path
}

func loadPaths() (*DataFile, error) {
	path := getDataPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &DataFile{Entries: []PathEntry{}}, nil
		}
		return nil, err
	}

	var df DataFile
	if err := json.Unmarshal(data, &df); err != nil {
		return nil, err
	}
	return &df, nil
}

func savePaths(df *DataFile) error {
	dir := getDataDirPath()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(df, "", "  ")
	if err != nil {
		return err
	}

	path := getDataPath()
	return os.WriteFile(path, data, 0644)
}

func addPath(alias string) error {
	if alias == "" {
		return fmt.Errorf("별칭을 입력해주세요")
	}

	currentDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("현재 디렉토리를 가져올 수 없습니다: %v", err)
	}

	df, err := loadPaths()
	if err != nil {
		return err
	}

	// 같은 별칭이 있으면 업데이트
	for i, entry := range df.Entries {
		if entry.Alias == alias {
			df.Entries[i].Path = currentDir
			return savePaths(df)
		}
	}

	// 없으면 추가
	df.Entries = append(df.Entries, PathEntry{
		Alias: alias,
		Path:  currentDir,
	})

	return savePaths(df)
}

func delPath(alias string) error {
	if alias == "" {
		return fmt.Errorf("별칭을 입력해주세요")
	}

	df, err := loadPaths()
	if err != nil {
		return err
	}

	newEntries := []PathEntry{}
	found := false
	for _, entry := range df.Entries {
		if entry.Alias == alias {
			found = true
			continue
		}
		newEntries = append(newEntries, entry)
	}

	if !found {
		return fmt.Errorf("\"%s\" 별칭을 찾을 수 없습니다", alias)
	}

	df.Entries = newEntries
	return savePaths(df)
}

func printUsage() {
	fmt.Println("PathManager - TUI 기반 디렉토리 경로 관리자")
	fmt.Println()
	fmt.Println("사용법:")
	fmt.Println("  pm add \"별칭\"     현재 디렉토리를 별칭과 함께 저장")
	fmt.Println("  pm del \"별칭\"     저장된 별칭의 경로를 삭제")
	fmt.Println("  pm                저장된 경로 목록을 TUI로 표시")
}

func main() {
	if len(os.Args) < 2 {
		// TUI 모드
		df, err := loadPaths()
		if err != nil {
			fmt.Fprintf(os.Stderr, "데이터 로딩 실패: %v\n", err)
			os.Exit(1)
		}

		m := model{
			entries: df.Entries,
			cursor:  0,
		}
		if len(m.entries) > 0 {
			m.cursor = 0
		}

		p := tea.NewProgram(m)
		finalModel, err := p.Run()
		if err != nil {
			fmt.Fprintf(os.Stderr, "에러 발생: %v\n", err)
			os.Exit(1)
		}

		mm := finalModel.(model)
		if mm.quitted {
			return
		}
		if mm.err != nil {
			fmt.Fprintf(os.Stderr, "에러 발생: %v\n", mm.err)
			os.Exit(1)
		}
		return
	}

	switch os.Args[1] {
	case "add":
		if len(os.Args) < 3 {
			fmt.Fprintf(os.Stderr, "에러: 별칭을 입력해주세요\n")
			fmt.Fprintf(os.Stderr, "사용법: pm add \"별칭\"\n")
			os.Exit(1)
		}
		alias := os.Args[2]
		alias = strings.Trim(alias, "\"'")

		if err := addPath(alias); err != nil {
			fmt.Fprintf(os.Stderr, "에러: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("저장됨: \"%s\" → %s\n", alias, mustGetwd())

	case "del":
		if len(os.Args) < 3 {
			fmt.Fprintf(os.Stderr, "에러: 별칭을 입력해주세요\n")
			fmt.Fprintf(os.Stderr, "사용법: pm del \"별칭\"\n")
			os.Exit(1)
		}
		alias := os.Args[2]
		alias = strings.Trim(alias, "\"'")

		if err := delPath(alias); err != nil {
			fmt.Fprintf(os.Stderr, "에러: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("삭제됨: \"%s\"\n", alias)

	case "help", "-h", "--help":
		printUsage()

	default:
		fmt.Fprintf(os.Stderr, "알 수 없는 명령어: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func mustGetwd() string {
	p, err := os.Getwd()
	if err != nil {
		return "<unknown>"
	}
	return p
}
