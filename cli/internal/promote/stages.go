package promote

import (
	"bytes"
	"errors"
	"fmt"
	"kaxafirme/kxf/internal/project"
	"os"
	"slices"

	"gopkg.in/yaml.v3"
)

const stagesFile = "promote.yml"

var defaultStages = "stages:\n  - main\n  - dev\n  - test\n  - prod\n"

// config is promote.yml, edited as a YAML tree so comments and every other key survive a stage change.
type config struct {
	path string
	doc  yaml.Node
}

func loadConfig(dir string) (*config, error) {
	path, err := project.File(dir)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		data = []byte(defaultStages) // ensure_stages_file creates it
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	c := &config{path: path}
	if err := yaml.Unmarshal(data, &c.doc); err != nil {
		return nil, fmt.Errorf("%s: %w", stagesFile, err)
	}
	if c.doc.Kind != yaml.DocumentNode || len(c.doc.Content) == 0 || c.doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%s: expected a mapping at the top level", stagesFile)
	}
	return c, nil
}

func (c *config) root() *yaml.Node { return c.doc.Content[0] }

// key returns the value node of a top-level key, or nil.
func (c *config) key(name string) *yaml.Node {
	m := c.root()
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == name {
			return m.Content[i+1]
		}
	}
	return nil
}

// Stages lists the stage hierarchy in order. A manifest without a stages key (a kaxf.yml written by
// kxf bin, for example) uses the default hierarchy, as a missing promote.yml always did.
func (c *config) Stages() []string {
	n := c.key("stages")
	if n == nil {
		return []string{"main", "dev", "test", "prod"}
	}
	var out []string
	if n.Kind == yaml.SequenceNode {
		for _, item := range n.Content {
			out = append(out, item.Value)
		}
	}
	return out
}

// CurrentStage is the STAGE environment variable, else current_stage from promote.yml.
func (c *config) CurrentStage(getenv func(string) string) string {
	if s := getenv("STAGE"); s != "" {
		return s
	}
	if n := c.key("current_stage"); n != nil {
		return n.Value
	}
	return ""
}

func (c *config) setStages(stages []string) {
	seq := c.key("stages")
	if seq == nil {
		m := c.root()
		seq = &yaml.Node{Kind: yaml.SequenceNode}
		m.Content = append([]*yaml.Node{{Kind: yaml.ScalarNode, Value: "stages"}, seq}, m.Content...)
	}
	// Reuse the existing scalar nodes so their comments stay attached.
	old := map[string]*yaml.Node{}
	for _, n := range seq.Content {
		old[n.Value] = n
	}
	seq.Content = seq.Content[:0]
	for _, s := range stages {
		if n, ok := old[s]; ok {
			seq.Content = append(seq.Content, n)
		} else {
			seq.Content = append(seq.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s})
		}
	}
}

func (c *config) save() error {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&c.doc); err != nil {
		return err
	}
	if err := enc.Close(); err != nil {
		return err
	}
	return os.WriteFile(c.path, buf.Bytes(), 0o644)
}

// ListStages prints the hierarchy, marking the current stage.
func ListStages(l logger, c *config, getenv func(string) string) {
	l.header("Stage Hierarchy")
	current := c.CurrentStage(getenv)
	for i, s := range c.Stages() {
		marker := ""
		if s == current {
			marker = " ← current"
		}
		fmt.Fprintf(l.out, "  [%d] %s%s\n", i, s, marker)
	}
}

// CreateStage adds a stage at the end, or before/after another one.
func CreateStage(l logger, c *config, name, before, after string) error {
	if name == "" {
		return errors.New("Stage name is required")
	}
	stages := c.Stages()
	if slices.Contains(stages, name) {
		return fmt.Errorf("Stage '%s' already exists", name)
	}
	if name == "main" {
		return errors.New("Cannot create stage named 'main' (it's the default entry stage)")
	}
	var next []string
	switch {
	case before != "":
		i := slices.Index(stages, before)
		if i < 0 {
			return notFound(before)
		}
		next = slices.Insert(slices.Clone(stages), i, name)
		defer l.success(fmt.Sprintf("Stage '%s' created before '%s'", name, before))
	case after != "":
		i := slices.Index(stages, after)
		if i < 0 {
			return notFound(after)
		}
		next = slices.Insert(slices.Clone(stages), i+1, name)
		defer l.success(fmt.Sprintf("Stage '%s' created after '%s'", name, after))
	default:
		next = append(slices.Clone(stages), name)
		defer l.success(fmt.Sprintf("Stage '%s' created at end of hierarchy", name))
	}
	c.setStages(next)
	return c.save()
}

// RemoveStage drops a stage (never main).
func RemoveStage(l logger, c *config, name string) error {
	if name == "" {
		return errors.New("Stage name is required")
	}
	stages := c.Stages()
	i := slices.Index(stages, name)
	if i < 0 {
		return notFound(name)
	}
	if name == "main" {
		return errors.New("Cannot remove 'main' stage (it's the default entry stage)")
	}
	c.setStages(slices.Delete(slices.Clone(stages), i, i+1))
	if err := c.save(); err != nil {
		return err
	}
	l.success(fmt.Sprintf("Stage '%s' removed", name))
	return nil
}

func notFound(stage string) error {
	return fmt.Errorf("Stage '%s' not found in hierarchy\nUse 'bin/promote stages list' to see available stages", stage)
}

// PreviousStage and NextStage mirror get_previous_stage / get_next_stage ("" at the ends or when unknown).
func PreviousStage(stages []string, stage string) string {
	if i := slices.Index(stages, stage); i > 0 {
		return stages[i-1]
	}
	return ""
}

func NextStage(stages []string, stage string) string {
	if i := slices.Index(stages, stage); i >= 0 && i < len(stages)-1 {
		return stages[i+1]
	}
	return ""
}
