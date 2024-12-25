package src

import (
	"bytes"
	"flag"
	"fmt"
	"github.com/cucumber/godog/colors"
	"os"
	"reflect"
)

var (
	output = bytes.Buffer{}
)

// Test is a test case that has a Name, Dependencies, LooseBeforeTest, Test, and AfterTest values
type Test struct {
	// Name is the name of the test. It is used to handle dependencies between tests.
	Name string
	// DependsOn holds the name of tests that must be run before this test.
	DependsOn []string
	// LooseBeforeTest is a function that is called before Test.
	LooseBeforeTest func() error
	// FixedBeforeTest is a function that must always be called before Test.
	// Variable initializations MUST be done in this function.
	FixedBeforeTest func() error
	// Test is a function that is called to run the test.
	Test func() error
	// AfterTest is a function that is called after Test.
	AfterTest func() error
	// Skip is a flag that indicates if the test should be skipped.
	Skip bool
}

// GetDependencyWithName returns a dependency test with the given name. It returns nil if no dependency with the given name is found.
func (test *Test) GetDependencyWithName(tests []Test, name string) *Test {
	for i := 0; i < len(test.DependsOn); i++ {
		if test.DependsOn[i] == name {
			return GetTestWithName(tests, name)
		}
	}
	return nil
}

// GetAllDependencies returns all dependencies of the given test which will be extracted from tests.
func (test *Test) GetAllDependencies(tests []Test) ([]Test, error) {
	var deps []Test
	var notFound []string
	for i := 0; i < len(test.DependsOn); i++ {
		dep := test.GetDependencyWithName(tests, test.DependsOn[i])
		if dep != nil {
			deps = append(deps, *dep)
		} else {
			notFound = append(notFound, test.DependsOn[i])
		}
	}
	if len(notFound) > 0 {
		return deps, fmt.Errorf("some dependencies not found: %+v", notFound)
	}
	return deps, nil
}

// sequential flag is used to run tests in sequence
var sequential = flag.Bool("s", true, "if set to true, it runs tests sequentially. default is true") // FIXME: parallel execution should be supported

// RunTests runs all tests registered in Tests
func RunTests(tests []Test) error {
	flag.Parse()
	failedCount := 0
	skippedCount := 0
	logger := NewLogger("")
	logger.SetOutput(&output)
	defer logger.SetOutput(os.Stdout)

	if *sequential {
		for i := 0; i < len(tests); i++ {
			if tests[i].Skip {
				skippedCount++
				continue
			}
			if err := runTest(tests[i], tests, nil, true, logger); err != nil {
				failedCount++
			}
		}
	} else {
		statuses := make([]chan int, len(tests))
		for i := 0; i < len(statuses); i++ {
			statuses[i] = make(chan int)
		}
		for i := 0; i < len(tests); i++ {
			i := i
			if tests[i].Skip {
				go func() {
					statuses[i] <- -1
				}()
				continue
			}
			go func() {
				_ = runTest(tests[i], tests, statuses[i], true, logger)
			}()

		}

		var cases []reflect.SelectCase
		for _, v := range statuses {
			cases = append(cases, reflect.SelectCase{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(v)})
		}
		for i := 0; i < len(statuses); i++ {
			chosen, value, _ := reflect.Select(cases)
			cases[chosen] = cases[len(cases)-1]
			cases = cases[:len(cases)-1]
			if value.Int() != 0 {
				if value.Int() == -1 {
					logger.Warnf("Skipping test %s\n", tests[chosen].Name)
					skippedCount++
				} else {
					failedCount++
				}
			}
		}
	}
	// summary: x passed, y failed
	summary(failedCount, skippedCount, len(tests)-failedCount-skippedCount)
	if failedCount != 0 {
		return fmt.Errorf("%d test cases failed", failedCount)
	}
	return nil
}

func summary(failed, skipped, passed int) {
	color := colors.Green
	if failed > 0 {
		color = colors.Red
	}
	fmt.Println(colors.Bold(color)("=======================SUMMARY======================="))
	defer fmt.Println(colors.Bold(color)("=======================SUMMARY======================="))
	fmt.Println(output.String())
	if failed == 0 {
		fmt.Printf("=> %s\n=> %s\n=> %s",
			colors.Green(fmt.Sprintf("%d tests passed", passed)),
			colors.Yellow(fmt.Sprintf("%d tests skipped", skipped)),
			colors.Green("Suit Succeeded\n"),
		)
	} else {
		fmt.Printf("=> %s\n=> %s\n=> %s\n=> %s",
			colors.Red(fmt.Sprintf("%d test cases failed, ", failed)),
			colors.Yellow(fmt.Sprintf("%d tests skipped", skipped)),
			colors.Green(fmt.Sprintf("%d tests passed", passed)),
			colors.Red("Suit Failed\n"),
		)
	}
}

// RunTest runs a single test. It returns an error if the test failed.
func RunTest(test Test, tests []Test) error {
	return runTest(test, tests, nil, true, NewLogger(""))
}

func runTest(test Test, tests []Test, channel chan int, runHooks bool, log *Logger) error {
	log = NewLogger(log.GetPrefix() + "-> " + test.Name + " ")

	if test.LooseBeforeTest != nil && runHooks {
		if err := test.LooseBeforeTest(); err != nil {
			log.Errorf("%s failed for LooseBeforeTest() with \"\"\"%v\"\"\"", test.Name, err)
			if channel != nil {
				channel <- 1
			}
			return err
		}
	}
	if len(test.DependsOn) > 0 {
		deps, err := test.GetAllDependencies(tests)
		if err != nil {
			log.Errorf("%s failed for GetAllDependencies() with \"\"\"%v\"\"\"", test.Name, err)
			if channel != nil {
				channel <- 1
			}
			return err
		}
		for i := 0; i < len(deps); i++ {
			if err := runTest(deps[i], tests, nil, false, log); err != nil {
				log.Errorf("%s failed for dependency %s with \"\"\"%v\"\"\"", test.Name, deps[i].Name, err)
				if channel != nil {
					channel <- 1
				}
				return err
			}
		}
	}
	if test.FixedBeforeTest != nil {
		if err := test.FixedBeforeTest(); err != nil {
			log.Errorf("%s failed for FixedBeforeTest() with \"\"\"%v\"\"\"", test.Name, err)
			if channel != nil {
				channel <- 1
			}
			return err
		}
	}
	if test.Test != nil {
		if err := test.Test(); err != nil {
			log.Errorf("%s failed for Test() with \"\"\"%v\"\"\"", test.Name, err)
			if channel != nil {
				channel <- 1
			}
			return err
		}
	}
	if test.AfterTest != nil && runHooks {
		if err := test.AfterTest(); err != nil {
			log.Errorf("%s failed for AfterTest() with \"\"\"%v\"\"\"", test.Name, err)
			if channel != nil {
				channel <- 1
			}
			return err
		}
	}
	log.Successf("%s passed", test.Name)
	if channel != nil {
		channel <- 0
	}
	return nil
}

// GetTestWithName returns a test with the given name. It returns nil if no test with the given name is found.
func GetTestWithName(tests []Test, name string) *Test {
	for i := 0; i < len(tests); i++ {
		if tests[i].Name == name {
			return &tests[i]
		}
	}
	return nil
}
