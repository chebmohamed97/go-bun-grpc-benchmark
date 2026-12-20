package main

import (
	"fmt"
	"golang-hello-world/logger"
	"golang-hello-world/user"
	"strings"
)

func main() {
	logger.InitLogger()
	log := logger.GetLogger()
	expected := NAME
	inputName := user.GetUserName()
	matches := strings.EqualFold(expected, inputName)
	fmt.Println(matches)
	log.Info("name comparison", "expected", expected, "input", inputName, "matches", matches)
}