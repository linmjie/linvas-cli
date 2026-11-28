package canvas

import (
	"encoding/json"
	"fmt"

	"github.com/linmjie/linvas-cli/account"
)

type Id uint64

// add more optional args later
func GetCourses(accountName string) ([]Course, error) {
	account, ok := account.Get(accountName)
	if !ok {
		return nil, fmt.Errorf("Getting course list: not a valid account: %v ", accountName)
	}

	responseBuf, err := account.GetBody("courses")
	if err != nil {
		return nil, fmt.Errorf("Getting course list: %v", err)
	}

	courses := []Course{}
	if err := json.Unmarshal(responseBuf, &courses); err != nil {
		return nil, fmt.Errorf("Getting course list: %v", err)
	}

	return courses, nil
}

type CourseId interface {
	Id | string
}

type Course struct {
	// api reference says id is a string but curl'ing it gives an integer so...
	Id   Id     `json:"id"`
	Name string `json:"name"`
	// ignore everything else lol
}

/*
Course json format
{
  "items": [
	{
	  "endAt": "2026-01-01T00:00:00.000Z",
	  "enrollmentRoles": [
		"text"
	  ],
	  "id": num,
	  "name": "text",
	  "restrictEnrollmentsToCourseDates": true,
	  "rootAccountId": "text",
	  "term": {
		"id": "text",
		"name": "text",
		"startDate": "2026-01-01T00:00:00.000Z",
		"endDate": "2026-01-01T00:00:00.000Z"
	  }
	}
  ],
  "meta": {}
}
*/
