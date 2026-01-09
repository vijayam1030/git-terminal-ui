package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type GitStatus struct {
	Branch   string
	Ahead    int
	Behind   int
	Unstaged []string
	Staged   []string
}

type Commit struct {
	Hash      string
	ShortHash string
	Author    string
	Date      string
	Message   string
}

func runGitCommand(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("%s: %s", err, stderr.String())
	}

	return out.String(), nil
}

func fetchStatus() tea.Msg {
	status, err := getGitStatus()
	return statusMsg{status: status, err: err}
}

func getGitStatus() (*GitStatus, error) {
	status := &GitStatus{
		Unstaged: []string{},
		Staged:   []string{},
	}

	// Get current branch
	branchOut, err := runGitCommand("rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return nil, err
	}
	status.Branch = strings.TrimSpace(branchOut)

	// Get ahead/behind count
	revListOut, err := runGitCommand("rev-list", "--left-right", "--count", "HEAD...@{u}")
	if err == nil {
		parts := strings.Fields(strings.TrimSpace(revListOut))
		if len(parts) >= 2 {
			fmt.Sscanf(parts[0], "%d", &status.Ahead)
			fmt.Sscanf(parts[1], "%d", &status.Behind)
		}
	}

	// Get status
	statusOut, err := runGitCommand("status", "--porcelain")
	if err != nil {
		return nil, err
	}

	for _, line := range strings.Split(statusOut, "\n") {
		if len(line) < 4 {
			continue
		}

		statusCode := line[:2]
		fileName := strings.TrimSpace(line[3:])

		// Check if staged (index changed)
		if statusCode[0] != ' ' && statusCode[0] != '?' {
			status.Staged = append(status.Staged, fileName)
		}

		// Check if unstaged (working tree changed)
		if statusCode[1] != ' ' || statusCode[0] == '?' {
			status.Unstaged = append(status.Unstaged, fileName)
		}
	}

	return status, nil
}

func fetchBranches() tea.Msg {
	branches, err := getGitBranches()
	return branchMsg{branches: branches, err: err}
}

func getGitBranches() ([]string, error) {
	out, err := runGitCommand("branch", "-a")
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(out), "\n")
	branches := make([]string, 0, len(lines))

	for _, line := range lines {
		if line != "" {
			branches = append(branches, line)
		}
	}

	return branches, nil
}

func fetchLog() tea.Msg {
	commits, err := getGitLog(50)
	return logMsg{commits: commits, err: err}
}

func getGitLog(count int) ([]Commit, error) {
	out, err := runGitCommand("log", fmt.Sprintf("-%d", count), "--pretty=format:%H|%h|%an|%ar|%s")
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(out), "\n")
	commits := make([]Commit, 0, len(lines))

	for _, line := range lines {
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "|", 5)
		if len(parts) < 5 {
			continue
		}

		commits = append(commits, Commit{
			Hash:      parts[0],
			ShortHash: parts[1],
			Author:    parts[2],
			Date:      parts[3],
			Message:   parts[4],
		})
	}

	return commits, nil
}

func stageFile(file string) tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("add", file)
		if err != nil {
			return statusMsg{err: err}
		}
		return fetchStatus()
	}
}

func unstageFile(file string) tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("reset", "HEAD", file)
		if err != nil {
			return statusMsg{err: err}
		}
		return fetchStatus()
	}
}

func stageAll() tea.Msg {
	_, err := runGitCommand("add", "-A")
	if err != nil {
		return statusMsg{err: err}
	}
	return fetchStatus()
}

func unstageAll() tea.Msg {
	_, err := runGitCommand("reset", "HEAD")
	if err != nil {
		return statusMsg{err: err}
	}
	return fetchStatus()
}

func doCommit(message string) tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("commit", "-m", message)
		if err != nil {
			return statusMsg{err: err}
		}
		return fetchStatus()
	}
}

func checkoutBranch(branchLine string) tea.Cmd {
	return func() tea.Msg {
		// Remove "* " prefix and trim whitespace
		branch := strings.TrimSpace(strings.TrimPrefix(branchLine, "* "))
		// Remove remotes/ prefix if present
		branch = strings.TrimPrefix(branch, "remotes/origin/")

		_, err := runGitCommand("checkout", branch)
		if err != nil {
			return statusMsg{err: err}
		}
		return tea.Batch(fetchStatus, fetchBranches, fetchLog)()
	}
}

func fetchDiff(file string, staged bool) tea.Cmd {
	return func() tea.Msg {
		args := []string{"diff"}
		if staged {
			args = append(args, "--cached")
		}
		args = append(args, file)

		out, err := runGitCommand(args...)
		return diffMsg{content: out, err: err}
	}
}

// Push/Pull/Fetch operations
func gitPush() tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("push")
		if err != nil {
			return statusMsg{err: err}
		}
		return fetchStatus()
	}
}

func gitPull() tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("pull")
		if err != nil {
			return statusMsg{err: err}
		}
		return tea.Batch(fetchStatus, fetchBranches, fetchLog)()
	}
}

func gitFetch() tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("fetch")
		if err != nil {
			return statusMsg{err: err}
		}
		return tea.Batch(fetchStatus, fetchBranches)()
	}
}

// Stash operations
func gitStash() tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("stash")
		if err != nil {
			return statusMsg{err: err}
		}
		return fetchStatus()
	}
}

func gitStashPop() tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("stash", "pop")
		if err != nil {
			return statusMsg{err: err}
		}
		return fetchStatus()
	}
}

func gitStashList() ([]string, error) {
	out, err := runGitCommand("stash", "list")
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return []string{}, nil
	}
	return lines, nil
}

// Rebase operations
func gitRebase(branch string) tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("rebase", branch)
		if err != nil {
			return statusMsg{err: err}
		}
		return tea.Batch(fetchStatus, fetchLog)()
	}
}

func gitRebaseAbort() tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("rebase", "--abort")
		if err != nil {
			return statusMsg{err: err}
		}
		return fetchStatus()
	}
}

func gitRebaseContinue() tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("rebase", "--continue")
		if err != nil {
			return statusMsg{err: err}
		}
		return fetchStatus()
	}
}

// Merge operations
func gitMerge(branch string) tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("merge", branch)
		if err != nil {
			return statusMsg{err: err}
		}
		return tea.Batch(fetchStatus, fetchLog)()
	}
}

func gitMergeAbort() tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("merge", "--abort")
		if err != nil {
			return statusMsg{err: err}
		}
		return fetchStatus()
	}
}

// Cherry-pick operations
func gitCherryPick(commitHash string) tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("cherry-pick", commitHash)
		if err != nil {
			return statusMsg{err: err}
		}
		return tea.Batch(fetchStatus, fetchLog)()
	}
}

// Tag operations
func gitCreateTag(name, message string) tea.Cmd {
	return func() tea.Msg {
		var err error
		if message != "" {
			_, err = runGitCommand("tag", "-a", name, "-m", message)
		} else {
			_, err = runGitCommand("tag", name)
		}
		if err != nil {
			return statusMsg{err: err}
		}
		return statusMsg{}
	}
}

func gitDeleteTag(name string) tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("tag", "-d", name)
		if err != nil {
			return statusMsg{err: err}
		}
		return statusMsg{}
	}
}

func getGitTags() ([]string, error) {
	out, err := runGitCommand("tag", "-l")
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return []string{}, nil
	}
	return lines, nil
}

// Remote operations
func getGitRemotes() ([]string, error) {
	out, err := runGitCommand("remote", "-v")
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return []string{}, nil
	}
	return lines, nil
}

// Amend commit
func gitAmendCommit(message string) tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("commit", "--amend", "-m", message)
		if err != nil {
			return statusMsg{err: err}
		}
		return tea.Batch(fetchStatus, fetchLog)()
	}
}

// Reset operations
func gitResetSoft(commitHash string) tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("reset", "--soft", commitHash)
		if err != nil {
			return statusMsg{err: err}
		}
		return tea.Batch(fetchStatus, fetchLog)()
	}
}

func gitResetMixed(commitHash string) tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("reset", "--mixed", commitHash)
		if err != nil {
			return statusMsg{err: err}
		}
		return tea.Batch(fetchStatus, fetchLog)()
	}
}

func gitResetHard(commitHash string) tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("reset", "--hard", commitHash)
		if err != nil {
			return statusMsg{err: err}
		}
		return tea.Batch(fetchStatus, fetchLog)()
	}
}

// Discard changes
func gitDiscardFile(file string) tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("checkout", "--", file)
		if err != nil {
			return statusMsg{err: err}
		}
		return fetchStatus()
	}
}

// Create new branch
func gitCreateBranch(name string) tea.Cmd {
	return func() tea.Msg {
		_, err := runGitCommand("checkout", "-b", name)
		if err != nil {
			return statusMsg{err: err}
		}
		return tea.Batch(fetchStatus, fetchBranches)()
	}
}

// Delete branch
func gitDeleteBranch(name string, force bool) tea.Cmd {
	return func() tea.Msg {
		flag := "-d"
		if force {
			flag = "-D"
		}
		_, err := runGitCommand("branch", flag, name)
		if err != nil {
			return statusMsg{err: err}
		}
		return fetchBranches()
	}
}
