package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// WarpPoint is a named directory destination. Path is kept as written in the
// config, so it may start with ~; use Dir to access the directory.
type WarpPoint struct {
	Name string
	Path string
}

// Dir returns the point's path with a leading ~ expanded to the home directory.
// The original wd zsh plugin stores paths under home that way.
func (p WarpPoint) Dir() (string, error) {
	if p.Path != "~" && !strings.HasPrefix(p.Path, "~/") {
		return p.Path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home directory: %w", err)
	}
	return filepath.Join(home, p.Path[1:]), nil
}

// Store persists warp points in the user's .warprc file.
type Store struct {
	path string
}

func newStore() (Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Store{}, fmt.Errorf("find home directory: %w", err)
	}
	return Store{path: filepath.Join(home, ".warprc")}, nil
}

func (s Store) Load() ([]WarpPoint, error) {
	contents, err := os.ReadFile(s.path)
	if err != nil {
		return nil, err
	}

	var points []WarpPoint
	indexes := make(map[string]int)
	for lineIndex, line := range strings.Split(string(contents), "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return nil, fmt.Errorf("invalid warp point at %s:%d", s.path, lineIndex+1)
		}

		point := WarpPoint{Name: parts[0], Path: parts[1]}
		if index, ok := indexes[point.Name]; ok {
			points[index] = point
			continue
		}
		indexes[point.Name] = len(points)
		points = append(points, point)
	}
	return points, nil
}

func (s Store) Get(name string) (string, error) {
	points, err := s.Load()
	if err != nil {
		return "", err
	}
	for _, point := range points {
		if point.Name == name {
			return point.Dir()
		}
	}
	return "", fmt.Errorf("warp point %q not found", name)
}

func (s Store) Put(name, path string) error {
	if name == "" || strings.Contains(name, ":") {
		return errors.New("warp point names must be non-empty and cannot contain ':'")
	}
	if path == "" {
		return errors.New("warp point paths must be non-empty")
	}
	// The config holds one point per line, so a line break would corrupt it.
	if strings.ContainsAny(name+path, "\r\n") {
		return errors.New("warp point names and paths cannot contain line breaks")
	}

	points, err := s.Load()
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	for index, point := range points {
		if point.Name == name {
			// Leave an equivalent ~ path as the user wrote it.
			if dir, err := point.Dir(); err == nil && dir == path {
				return nil
			}
			points[index].Path = path
			return s.Save(points)
		}
	}
	return s.Save(append(points, WarpPoint{Name: name, Path: path}))
}

func (s Store) Remove(name string) error {
	points, err := s.Load()
	if err != nil {
		return err
	}

	filtered := make([]WarpPoint, 0, len(points))
	for _, point := range points {
		if point.Name != name {
			filtered = append(filtered, point)
		}
	}
	if len(filtered) == len(points) {
		return fmt.Errorf("warp point %q not found", name)
	}
	return s.Save(filtered)
}

// Clean removes points whose directories no longer exist and returns them. With
// dryRun it only reports them, leaving the config unchanged.
func (s Store) Clean(dryRun bool) ([]WarpPoint, error) {
	points, err := s.Load()
	if err != nil {
		return nil, err
	}

	var missing []WarpPoint
	filtered := make([]WarpPoint, 0, len(points))
	for _, point := range points {
		dir, err := point.Dir()
		if err != nil {
			return nil, err
		}
		if _, err := os.Stat(dir); err == nil {
			filtered = append(filtered, point)
		} else if errors.Is(err, fs.ErrNotExist) {
			missing = append(missing, point)
		} else {
			return nil, fmt.Errorf("check warp point %q: %w", point.Name, err)
		}
	}
	if dryRun || len(missing) == 0 {
		return missing, nil
	}
	if err := s.Save(filtered); err != nil {
		return nil, err
	}
	return missing, nil
}

// resolvePath follows symlinks to the file that holds the config, so saving
// updates a symlinked .warprc's target instead of replacing the link.
func (s Store) resolvePath() (string, error) {
	resolved, err := filepath.EvalSymlinks(s.path)
	if err == nil {
		return resolved, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("resolve %s: %w", s.path, err)
	}
	// Either there is no config yet, or it links to a file not created yet.
	target, err := os.Readlink(s.path)
	if err != nil {
		return s.path, nil
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(s.path), target)
	}
	return target, nil
}

func (s Store) Save(points []WarpPoint) error {
	configPath, err := s.resolvePath()
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(configPath), ".warprc-")
	if err != nil {
		return fmt.Errorf("create temporary config: %w", err)
	}
	temporaryPath := file.Name()
	defer os.Remove(temporaryPath)

	if err := file.Chmod(0600); err != nil {
		file.Close()
		return fmt.Errorf("set temporary config permissions: %w", err)
	}
	var contents strings.Builder
	for _, point := range points {
		contents.WriteString(point.Name)
		contents.WriteByte(':')
		contents.WriteString(point.Path)
		contents.WriteByte('\n')
	}
	if _, err := file.WriteString(contents.String()); err != nil {
		file.Close()
		return fmt.Errorf("write temporary config: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close temporary config: %w", err)
	}
	if err := os.Rename(temporaryPath, configPath); err != nil {
		return fmt.Errorf("replace config: %w", err)
	}
	return nil
}
