package main

import (
	"fmt"
	"github.com/wb-go/wbf/zlog"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"
)

func startContainers(startedContainers []string) ([]string, bool) {
	for _, comp := range composeFiles {
		err := startCompose(comp)
		if err != nil {
			log.Printf("Error on startup %s: %v", comp, err)
			cleanup(startedContainers)
			return nil, true
		}
		startedContainers = append(startedContainers, comp)
	}
	zlog.Logger.Info().Msg(fmt.Sprintf("started containers %s", startedContainers))
	return startedContainers, false
}

func startCompose(dockerCompose string) error {
	cmd := exec.Command("docker-compose", "-f", dockerCompose, "up", "-d")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func waitForContainers(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	compNames, err := getContainersByProject("l31")
	if err != nil {
		return err
	}

	for {
		allHealthy := true
		for _, name := range compNames {
			cmd := exec.Command("docker", "inspect", "-f", "{{.State.Health.Status}}", name)
			output, err := cmd.Output()
			if err != nil {
				log.Printf("error inspecting container %s: %v", name, err)
				allHealthy = false
				continue
			}
			status := strings.TrimSpace(string(output))
			zlog.Logger.Info().Msg(fmt.Sprintf("Container %s health status: %s", name, status))
			if status != "healthy" {
				allHealthy = false
			}
		}

		if allHealthy {
			zlog.Logger.Info().Msg("All containers are healthy.")
			return nil
		}

		if time.Now().After(deadline) {
			return fmt.Errorf("timeout waiting for containers to become healthy")
		}
		zlog.Logger.Info().Msg("Waiting for containers to become healthy...")
		time.Sleep(2 * time.Second)
	}
}

func getContainersByProject(projectName string) ([]string, error) {
	cmd := exec.Command("docker", "ps", "--filter", "label=app.name="+projectName, "--format", "{{.Names}}")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	names := strings.Split(strings.TrimSpace(string(output)), "\n")
	return names, nil
}

func cleanup(files []string) {
	for _, file := range files {
		err := exec.Command("docker-compose", "-f", file, "down").Run()
		if err != nil {
			log.Printf("Stopping error %s: %v", file, err)
		}
	}
}
