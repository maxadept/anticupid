package entities

import "math"

type StatusEffect int

const (
	EffectNone    StatusEffect = iota
	EffectSlowed                // Move at Value * 100% speed
	EffectRumored               // Explode (deal AoE damage) on pair formation
	EffectHasted                // Move at Value * 100% speed (>1.0 = faster)
)

type ActiveEffect struct {
	Effect    StatusEffect
	Remaining float64
	Value     float64
}

func HasEffect(effects []ActiveEffect, target StatusEffect) bool {
	for i := range effects {
		if effects[i].Remaining > 0 && effects[i].Effect == target {
			return true
		}
	}
	return false
}

func ApplyEffect(effects *[]ActiveEffect, newEffect ActiveEffect) bool {
	for i := range *effects {
		e := &(*effects)[i]
		if e.Effect != newEffect.Effect || e.Remaining <= 0 {
			continue
		}
		switch newEffect.Effect {
		case EffectSlowed:
			if newEffect.Value < e.Value {
				e.Value = newEffect.Value
			}
			e.Remaining = math.Max(e.Remaining, newEffect.Remaining)
			return true
		case EffectHasted:
			if newEffect.Value > e.Value {
				e.Value = newEffect.Value
			}
			e.Remaining = math.Max(e.Remaining, newEffect.Remaining)
			return true
		case EffectRumored:
			e.Remaining = math.Max(e.Remaining, newEffect.Remaining)
			return true
		}
	}

	*effects = append(*effects, newEffect)
	return true
}

func TickEffects(effects []ActiveEffect, dt float64) []ActiveEffect {
	writeIdx := 0
	for i := range effects {
		if effects[i].Remaining <= 0 {
			continue
		}
		effects[i].Remaining -= dt
		if effects[i].Remaining <= 0 {
			continue
		}
		effects[writeIdx] = effects[i]
		writeIdx++
	}
	return effects[:writeIdx]
}

func EffectiveSpeedModifier(effects []ActiveEffect) float64 {
	slow := 1.0
	haste := 1.0
	for _, e := range effects {
		if e.Remaining <= 0 {
			continue
		}
		if e.Effect == EffectSlowed && e.Value < slow {
			slow = e.Value
		}
		if e.Effect == EffectHasted && e.Value > haste {
			haste = e.Value
		}
	}
	return slow * haste
}

func HasRumored(effects []ActiveEffect) bool {
	return HasEffect(effects, EffectRumored)
}
