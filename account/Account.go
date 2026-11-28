package account

type Account struct {
	Name          string
	Token         string
	Url           string
	CourseAliases map[string]Id
}

func (this *Account) AddCourseAlias(alias string, courseId Id) bool {
	this.CourseAliases[alias] = courseId
	return true
}

func (this *Account) GetCourseByAlias(alias string) (Id, bool) {
	id, ok := this.CourseAliases[alias]
	return id, ok
}
