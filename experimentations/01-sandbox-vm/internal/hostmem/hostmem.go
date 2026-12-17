// Package hostmem mesure la mémoire résidente (RSS) des processus de la VM
// sur le Mac. Le RSS est la RAM physique réellement engagée par le processus,
// contrairement à la VSZ qui n'est que de l'espace d'adressage virtuel.
//
// Implémentation : une lecture de `ps`, sans dépendance externe. gopsutil
// donnerait la même information ; on garde ps pour éviter une dépendance
// pour ~30 lignes.
package hostmem

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// Process décrit un processus trouvé par ps.
type Process struct {
	PID     int
	RSSKiB  int64
	Command string
}

// Find renvoie les processus dont la ligne de commande contient needle.
// -ww évite que ps tronque la ligne quand la sortie n'est pas un terminal.
func Find(needle string) ([]Process, error) {
	out, err := exec.Command("ps", "-axww", "-o", "pid=,rss=,command=").Output()
	if err != nil {
		return nil, fmt.Errorf("ps: %w", err)
	}
	return parsePS(string(out), needle), nil
}

// parsePS filtre la sortie de `ps -o pid=,rss=,command=` sur needle.
func parsePS(out, needle string) []Process {
	var procs []Process
	for _, m := range psLine.FindAllStringSubmatch(out, -1) {
		pid, _ := strconv.Atoi(m[1])
		rss, _ := strconv.ParseInt(m[2], 10, 64)
		cmd := m[3]
		if !strings.Contains(cmd, needle) {
			continue
		}
		procs = append(procs, Process{PID: pid, RSSKiB: rss, Command: cmd})
	}
	return procs
}

// psLine capture pid et rss (colonnes alignées par ps, donc espaces variables)
// puis la commande telle quelle. Les captures ne sont que des chiffres : Atoi
// et ParseInt ne peuvent pas échouer sur elles, l'erreur est donc ignorée.
var psLine = regexp.MustCompile(`(?m)^[ \t]*(\d+)[ \t]+(\d+)[ \t]+(.*?)[ \t]*$`)

// TotalRSSMiB additionne le RSS (en MiB) des processus qui correspondent à needle.
// Retourne 0 sans erreur si rien ne correspond : l'absence de processus est une
// valeur valide (VM arrêtée). En cas d'échec de ps, retourne -1 et l'erreur, pour
// ne jamais écrire un 0 qui ressemblerait à une mesure.
func TotalRSSMiB(needle string) (int64, error) {
	procs, err := Find(needle)
	if err != nil {
		return -1, err
	}
	var total int64
	for _, p := range procs {
		total += p.RSSKiB
	}
	return total / 1024, nil
}

// RSSMiBOfPID returns the RSS (MiB) of one process, from its PID. Children
// are not counted. An unknown PID is an error, never a 0.
func RSSMiBOfPID(pid int) (int64, error) {
	out, err := exec.Command("ps", "-o", "rss=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return -1, fmt.Errorf("ps -p %d: %w", pid, err)
	}
	kib, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	if err != nil {
		return -1, fmt.Errorf("ps -p %d: %w", pid, err)
	}
	return kib / 1024, nil
}
