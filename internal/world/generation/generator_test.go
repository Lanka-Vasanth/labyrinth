package generation

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

func TestPuzzleGeneration(t *testing.T) {
	const seedCount = 100

	configs := []Config{
		DefaultConfig(),
	}

	for players := MinPlayers; players <= MaxPlayers; players++ {
		configs = append(
			configs,
			ConfigForPlayers(players),
		)
	}

	for _, base := range configs {
		name := fmt.Sprintf(
			"%dplayers_%dx%d",
			base.PlayerCount,
			base.Width,
			base.Height,
		)

		t.Run(name, func(t *testing.T) {
			started := time.Now()

			succeeded := 0
			failed := 0

			var total time.Duration
			var slowest time.Duration
			var slowestSeed int64

			for seed := int64(1); seed <= seedCount; seed++ {
				cfg := base
				cfg.Seed = seed

				generationStarted := time.Now()

				w, err := Generate(cfg)

				elapsed := time.Since(generationStarted)
				total += elapsed

				if elapsed > slowest {
					slowest = elapsed
					slowestSeed = seed
				}

				if err != nil {
					failed++

					t.Errorf(
						"seed=%d generation failed: %v",
						seed,
						err,
					)

					continue
				}

				succeeded++

				if len(w.Switches) != cfg.PlayerCount {
					t.Errorf(
						"seed=%d switches=%d expected=%d",
						seed,
						len(w.Switches),
						cfg.PlayerCount,
					)
				}

				if hasInitialSwitchHit(w) {
					t.Errorf(
						"seed=%d has an initial switch hit",
						seed,
					)
				}

				// Check reproducibility for selected seeds.
				if seed == 1 || seed == seedCount {
					second, err := Generate(cfg)
					if err != nil {
						t.Errorf(
							"seed=%d regeneration failed: %v",
							seed,
							err,
						)

						continue
					}

					if !reflect.DeepEqual(w, second) {
						t.Errorf(
							"seed=%d generation is not deterministic",
							seed,
						)
					}
				}
			}

			t.Logf(
				"players=%d size=%dx%d "+
					"succeeded=%d failed=%d "+
					"average=%s slowest=%s "+
					"slowestSeed=%d total=%s",
				base.PlayerCount,
				base.Width,
				base.Height,
				succeeded,
				failed,
				total/time.Duration(seedCount),
				slowest,
				slowestSeed,
				time.Since(started),
			)
		})
	}
}
