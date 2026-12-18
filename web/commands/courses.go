package commands

import (
	"context"
	"flag"
	"fmt"
	"io/fs"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/actions"
	"app/guided"
	"app/resources"
	"app/support/languages"
)

// ValidateCourses checks the guided courses' files: structure, ids, glosses,
// answers and the words each exercise may use.
type ValidateCourses struct {
	dir string
}

func (*ValidateCourses) Name() string { return "courses:validate" }
func (*ValidateCourses) Description() string {
	return "Check the guided courses in resources/courses for mistakes"
}

func (v *ValidateCourses) Flags(flags *flag.FlagSet) {
	flags.StringVar(&v.dir, "dir", "", "Check the courses in this folder instead of the built-in ones")
}

func (*ValidateCourses) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "COURSE", Description: "Only these courses, by folder name (es-en)", Many: true}}
}

func (v *ValidateCourses) Run(ctx context.Context, c *console.Console) error {
	fsys := coursesFS(v.dir)

	var problems []guided.Problem
	if len(c.Args) == 0 {
		problems = guided.Validate(fsys, languages.Codes())
	}
	for _, dir := range c.Args {
		problems = append(problems, guided.ValidateCourse(fsys, dir, languages.Codes())...)
	}

	errors := 0
	for _, problem := range problems {
		if problem.Warning {
			c.Warn(problem.String())
		} else {
			errors++
			c.Error(problem.String())
		}
	}
	if errors > 0 {
		c.Errorf("%d errors and %d warnings.", errors, len(problems)-errors)
		return console.Exit(1)
	}

	courses, err := guided.Load(fsys)
	if err != nil {
		return err
	}
	c.Successf("%d courses are valid (%d warnings).", count(courses, c.Args), len(problems))

	return nil
}

// ImportCourses writes the guided courses into the database. It runs after
// migrate on every deploy; unchanged courses are skipped.
type ImportCourses struct {
	dir   string
	force bool
}

func (*ImportCourses) Name() string { return "courses:import" }
func (*ImportCourses) Description() string {
	return "Import the guided courses into the database, after checking them"
}

func (i *ImportCourses) Flags(flags *flag.FlagSet) {
	flags.StringVar(&i.dir, "dir", "", "Import the courses in this folder instead of the built-in ones")
	flags.BoolVar(&i.force, "force", false, "Import courses whose files haven't changed too")
}

func (i *ImportCourses) Run(ctx context.Context, c *console.Console) error {
	fsys := coursesFS(i.dir)

	errors := 0
	for _, problem := range guided.Validate(fsys, languages.Codes()) {
		if !problem.Warning {
			errors++
			c.Error(problem.String())
		}
	}
	if errors > 0 {
		c.Errorf("Nothing was imported: fix the %d errors first (laravel courses:validate).", errors)
		return console.Exit(1)
	}

	courses, err := guided.Load(fsys)
	if err != nil {
		return err
	}
	results, err := actions.ImportCourses(ctx, courses, i.force)
	if err != nil {
		return err
	}
	for _, result := range results {
		if result.Unchanged {
			c.Info(fmt.Sprintf("%s is unchanged.", result.Slug))
			continue
		}
		c.Successf("%s: %d units, %d lessons, %d exercises.", result.Slug, result.Units, result.Lessons, result.Exercises)
	}

	return nil
}

func coursesFS(dir string) fs.FS {
	if dir != "" {
		return os.DirFS(dir)
	}

	return resources.Courses
}

func count(courses []guided.Course, only []string) int {
	if len(only) > 0 {
		return len(only)
	}

	return len(courses)
}
