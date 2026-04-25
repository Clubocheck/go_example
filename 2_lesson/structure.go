package main

import (
	"fmt"
)

type ts struct {
	On          bool
	Ammo, Power int
}

func (c *ts) Shoot() bool {
	if c.On {
		if c.Ammo > 0 {
			c.Ammo--
			return true
		} else {
			return false
		}
	} else {
		return false
	}
}

func (c *ts) RideBike() bool {
	if c.On {
		if c.Power > 0 {
			c.Power--
			return true
		} else {
			return false
		}
	} else {
		return false
	}
}

func srtct() {
	/*tf := ts{true, 1, 2}
	testStruct := &tf*/
	testStruct := new(ts)
	fmt.Print(testStruct)

}
