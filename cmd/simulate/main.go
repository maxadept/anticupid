package main

import (
	"anticupid/entities"
	"anticupid/simulate"
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: simulate <level.json> [cmd ...]")
		os.Exit(1)
	}

	sim, err := simulate.NewSimulator(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if len(os.Args) >= 3 && os.Args[2] == "batch" {
		runBatch(sim, os.Args[3:])
		return
	}

	runInteractive(sim)
}

func runBatch(sim *simulate.Simulator, cmds []string) {
	fmt.Printf("# L%d %s | $%d\n", sim.Level().Number, sim.Level().Name, sim.State().Money)
	printState(sim)
	for _, cmd := range cmds {
		exec(sim, strings.Fields(cmd))
	}
}

func runInteractive(sim *simulate.Simulator) {
	fmt.Printf("L%d %s | $%d\n", sim.Level().Number, sim.Level().Name, sim.State().Money)
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		args := strings.Fields(line)
		if args[0] == "quit" || args[0] == "q" {
			return
		}
		exec(sim, args)
	}
}

func exec(sim *simulate.Simulator, args []string) {
	if len(args) == 0 {
		return
	}
	switch args[0] {
	case "slots":
		printSlots(sim)
	case "place":
		if len(args) < 3 {
			fmt.Println("  usage: place <tower_type> <slot_index>")
			return
		}
		idx, _ := strconv.Atoi(args[2])
		placeSlot(sim, args[1], idx)
	case "wait":
		if len(args) < 2 {
			fmt.Println("  usage: wait <seconds>")
			return
		}
		sec, _ := strconv.ParseFloat(args[1], 64)
		sim.TickDuration(sec)
		printState(sim)
	case "waitto":
		if len(args) < 2 {
			fmt.Println("  usage: waitto <gametime>")
			return
		}
		target, _ := strconv.ParseFloat(args[1], 64)
		delta := target - sim.State().ElapsedTime
		if delta > 0 {
			sim.TickDuration(delta)
		}
		printState(sim)
	case "state", "s":
		printState(sim)
	case "enemies", "e":
		printEnemies(sim)
	case "towers", "t":
		printTowers(sim)
	case "end":
		for !sim.IsGameOver() {
			sim.Tick()
		}
		printState(sim)
		printStars(sim)
	case "speed":
		if len(args) < 2 {
			fmt.Println("  usage: speed <multiplier>")
			return
		}
		mult, _ := strconv.ParseFloat(args[1], 64)
		if mult < 0.01 {
			mult = 1.0
		}
		sim.SetSpeed(mult)
		fmt.Printf("  speed %.0fx\n", mult)
	default:
		fmt.Printf("  unknown: %s\n", args[0])
	}
}

func printSlots(sim *simulate.Simulator) {
	slots := sim.GetSlots()
	avail := 0
	for _, s := range slots {
		if s.State == "available" {
			avail++
		}
	}
	fmt.Printf("  %d available:\n", avail)
	lastKey := ""
	for _, s := range slots {
		key := fmt.Sprintf("(%d,%d)", s.Col, s.Row)
		if key != lastKey {
			lastKey = key
			rm := ""
			if s.RangeMod != 1.0 {
				rm = fmt.Sprintf(" r%+.0f%%", (s.RangeMod-1.0)*100)
			}
			fmt.Printf("  %-6s %-8s %s  %s\n", key, s.Terrain, s.State, rm)
		}
		if s.State == "available" {
			fmt.Printf("    [%d] sub=(%d,%d) x=%.0f y=%.0f\n", s.Index, s.SubCol, s.SubRow, s.CenterX, s.CenterY)
		}
	}
}

func placeSlot(sim *simulate.Simulator, typeName string, idx int) {
	tt, ok := towerMap[typeName]
	if !ok {
		fmt.Printf("  unknown: %s\n", typeName)
		return
	}
	if err := sim.PlaceTower(idx, tt); err != nil {
		fmt.Printf("  error: %v\n", err)
		return
	}
	fmt.Printf("  OK $=%d\n", sim.State().Money)
}

func printEnemies(sim *simulate.Simulator) {
	es := sim.GetEnemies()
	n := 0
	for _, e := range es {
		if !e.Active {
			continue
		}
		n++
	}
	if n == 0 {
		fmt.Println("  none")
		return
	}
	fmt.Printf("  %d active:\n", n)
	for _, e := range es {
		if !e.Active {
			continue
		}
		sl := ""
		if e.Slowed {
			sl = " SLOW"
		}
		fmt.Printf("  %s %-8s hp=%-4d c=%-2d r=%-2d%s\n", e.Gender, e.EnemyType, e.HP, e.Col, e.Row, sl)
	}
}

func printTowers(sim *simulate.Simulator) {
	for _, t := range sim.GetTowers() {
		fmt.Printf("  %-12s col=%-2d row=%-2d dmg=%.0f kills=%d\n", t.Type, t.Col, t.Row, t.Damage, t.Kills)
	}
}

func printState(sim *simulate.Simulator) {
	st := sim.State()
	tag := ""
	if st.GameOver {
		if st.LevelDone {
			tag = " DONE"
		} else {
			tag = " DEAD"
		}
	}
	fmt.Printf("  t=%.1f w=%d hearts=%d $=%d alive=%d%s\n",
		st.ElapsedTime, st.WaveNum, st.Hearts, st.Money, st.EnemyCount, tag)
}

func printStars(sim *simulate.Simulator) {
	st := sim.State()
	stars := starRating(st.Hearts, st.MaxCouples)
	s := fmt.Sprintf("%d stars", stars)
	if stars == 3 {
		s = "⭐⭐⭐"
	} else if stars == 2 {
		s = "⭐⭐"
	} else if stars == 1 {
		s = "⭐"
	}
	fmt.Printf("  RESULT: %s (hearts=%d maxCouples=%d)\n", s, st.Hearts, st.MaxCouples)
}

func starRating(hearts, maxCouples int) int {
	if maxCouples == 0 {
		return 3
	}
	pct := float64(hearts) / float64(maxCouples) * 100
	switch {
	case pct <= 20:
		return 3
	case pct <= 50:
		return 2
	case pct <= 80:
		return 1
	default:
		return 0
	}
}

var towerMap = map[string]entities.TowerType{
	"couch":       entities.TypeCouch,
	"evil_tongue": entities.TypeEvilTongue,
	"self_doubt":  entities.TypeSelfDoubt,
	"phone":       entities.TypePhone,
	"pet":         entities.TypePet,
	"stereotype":  entities.TypeStereotype,
	"jealous_jolt": entities.TypeJealousJolt,
	"love_bomb":   entities.TypeLoveBomb,
	"premature_bomb": entities.TypePrematureBomb,
}
