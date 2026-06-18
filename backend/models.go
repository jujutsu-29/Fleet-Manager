package main

type Vehicle struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Status          string `json:"status"`
	Altitude        int    `json:"altitude"`
	PropulsionLevel int    `json:"propulsionLevel"`
}
