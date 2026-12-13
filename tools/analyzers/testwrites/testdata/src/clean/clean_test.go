package clean

import (
	"testing"

	"github.com/getsphericon/sphericon/ent"
)

func TestWriteIsTheSubject(t *testing.T) {
	s := &ent.Scoped{}
	// test writes: the scoped wrapper's Create is the subject
	s.Tag().Create().SetName("a").SaveX()

	s.Tag().Create().SaveX() // test writes: trailing reason

	// test writes: a chain split over lines is one statement
	s.Tag().
		Create().
		SetName("a").
		SaveX()
}

func TestUpdateIsTheSubject(t *testing.T) {
	c := &ent.Client{}
	// test writes: the hook fires on this update
	c.Tag.UpdateOneID(1).SetName("b").ExecX()
}

func TestDeleteIsTheSubject(t *testing.T) {
	c := &ent.Client{}
	// test writes: the guard refuses this delete
	c.Tag.DeleteOneID(1)
}
