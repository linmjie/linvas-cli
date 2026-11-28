package main

import (
	"fmt"
	"log"

	"github.com/linmjie/linvas-cli/account"
	"github.com/linmjie/linvas-cli/canvas"
)

func main() {
	defer func() {
		err := account.Serialize()
		if err != nil {
			log.Fatal(err)
		}
	}()

	err := account.Deserialize()
	if err != nil {
	    log.Fatal(err)
	}
}

func randomTesting() {
	// hardcoded testing; no cli args yet
	_, ok := account.Get("gsst")
	if !ok {
		log.Fatal("bruh")
	}
	// fmt.Println(zeaccount)

	courses, err := canvas.GetCourses("gsst")
	if err != nil {
		log.Fatal(err)
	}
	for _, course := range courses {
		fmt.Printf("id: %-6v course name: %-50v\n", course.Id, course.Name)
	}
	fmt.Println()

	// hardcoded index
	// index 4 corresponds to cs
	assignments, err := canvas.GetAssignments("gsst", courses[4].Id)
	if err != nil {
	    log.Fatal(err)
	}
	for _, assignment := range assignments {
		fmt.Printf("id: %-6v assignment name: %-50v\n", assignment.Id, assignment.Name)
	}
}
