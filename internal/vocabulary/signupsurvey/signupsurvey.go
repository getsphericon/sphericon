// Package signupsurvey names the answers of the sign-up survey.
package signupsurvey

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Role is the role a person gave in the sign-up survey.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type Role string

const (
	Founder   Role = "founder"
	Marketer  Role = "marketer"
	Developer Role = "developer"
	Product   Role = "product"
	OtherRole Role = "other"
)

// roleOrder is every Role, in the order of the closed list.
var roleOrder = closedset.Order[Role]{
	Founder:   0,
	Marketer:  1,
	Developer: 2,
	Product:   3,
	OtherRole: 4,
}

// Values is every Role as a string, for the ent enum columns typed with it.
func (Role) Values() []string { return roleOrder.Values() }

// CompanySize is the company size a person gave.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type CompanySize string

const (
	Size1         CompanySize = "1"
	Size2To10     CompanySize = "2_10"
	Size11To50    CompanySize = "11_50"
	Size51To200   CompanySize = "51_200"
	Size201To1000 CompanySize = "201_1000"
	Size1000Plus  CompanySize = "1000_plus"
	OtherSize     CompanySize = "other"
)

// companySizeOrder is every CompanySize, in the order of the closed list.
var companySizeOrder = closedset.Order[CompanySize]{
	Size1:         0,
	Size2To10:     1,
	Size11To50:    2,
	Size51To200:   3,
	Size201To1000: 4,
	Size1000Plus:  5,
	OtherSize:     6,
}

// Values is every CompanySize as a string, for the ent enum columns typed with it.
func (CompanySize) Values() []string { return companySizeOrder.Values() }

// MainGoal is the main goal a person gave.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type MainGoal string

const (
	Broadcasts  MainGoal = "broadcasts"
	Automations MainGoal = "automations"
	Tracking    MainGoal = "tracking"
	Contacts    MainGoal = "contacts"
	Exploring   MainGoal = "exploring"
	OtherGoal   MainGoal = "other"
)

// mainGoalOrder is every MainGoal, in the order of the closed list.
var mainGoalOrder = closedset.Order[MainGoal]{
	Broadcasts:  0,
	Automations: 1,
	Tracking:    2,
	Contacts:    3,
	Exploring:   4,
	OtherGoal:   5,
}

// Values is every MainGoal as a string, for the ent enum columns typed with it.
func (MainGoal) Values() []string { return mainGoalOrder.Values() }

// HeardFrom is where a person heard of the app.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type HeardFrom string

const (
	Search         HeardFrom = "search"
	Github         HeardFrom = "github"
	Social         HeardFrom = "social"
	Recommendation HeardFrom = "recommendation"
	OtherSource    HeardFrom = "other"
)

// heardFromOrder is every HeardFrom, in the order of the closed list.
var heardFromOrder = closedset.Order[HeardFrom]{
	Search:         0,
	Github:         1,
	Social:         2,
	Recommendation: 3,
	OtherSource:    4,
}

// Values is every HeardFrom as a string, for the ent enum columns typed with it.
func (HeardFrom) Values() []string { return heardFromOrder.Values() }
