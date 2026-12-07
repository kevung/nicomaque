package tournoi_test

import (
	"encoding/json"
	"math/rand"
	"testing"
	"time"

	tournoi "github.com/kevung/nicomaque"
	"github.com/kevung/nicomaque/sim"
)

// meneur : un tournoi mené pas à pas, chaque événement une minute après le précédent, et le
// journal qu'il écrit.
type meneur struct {
	t   *testing.T
	st  *tournoi.State
	j   tournoi.Journal
	now time.Time
}

func nouveauMeneur(t *testing.T, cfg tournoi.Config, n int) *meneur {
	t.Helper()
	now := time.Date(2026, 9, 7, 10, 0, 0, 0, time.UTC)
	st, created, err := tournoi.New(cfg, 4, now)
	if err != nil {
		t.Fatal(err)
	}
	p := &meneur{t: t, st: st, j: tournoi.Journal{created}, now: now}
	for _, j := range sim.Champ(n, 6, 2, 2, 10, rand.New(rand.NewSource(7))) {
		p.doit(tournoi.PlayerAddedEvent(j, now))
	}
	return p
}

// apply applique ev et ne l'écrit au journal que s'il est accepté.
func (p *meneur) apply(ev tournoi.Event) error {
	if err := p.st.Apply(ev); err != nil {
		return err
	}
	p.j = append(p.j, ev)
	return nil
}

func (p *meneur) doit(ev tournoi.Event) {
	p.t.Helper()
	if err := p.apply(ev); err != nil {
		p.t.Fatalf("%s : %v", ev.Kind, err)
	}
}

func (p *meneur) tick() time.Time {
	p.now = p.now.Add(time.Minute)
	return p.now
}

// une : applique la première action proposée de ce genre dans cette phase ; faux s'il n'y en a pas.
func (p *meneur) une(kind tournoi.ActionKind, phase int) bool {
	p.t.Helper()
	for _, a := range p.st.ProposeAt(p.now) {
		if a.Kind != kind || a.Phase != phase {
			continue
		}
		ev, err := p.st.EventFromAction(a, p.tick())
		if err != nil {
			p.t.Fatal(err)
		}
		p.doit(ev)
		return true
	}
	return false
}

// vague : tirages, exemptions et lancements de la phase tant qu'il y en a ; rend les matchs lancés.
func (p *meneur) vague(phase int) []*tournoi.Match {
	p.t.Helper()
	avant := map[tournoi.MatchID]bool{}
	for id := range p.st.Matches {
		avant[id] = true
	}
	for p.une(tournoi.ActDraw, phase) || p.une(tournoi.ActBye, phase) || p.une(tournoi.ActStartMatch, phase) {
	}
	var out []*tournoi.Match
	for _, id := range p.st.MatchOrder {
		if !avant[id] {
			out = append(out, p.st.Matches[id])
		}
	}
	return out
}

// solde : le joueur A gagne chacun de ces matchs.
func (p *meneur) solde(ms []*tournoi.Match) {
	p.t.Helper()
	for _, m := range ms {
		p.doit(tournoi.ResultEvent(m.ID, m.A, m.Length, 0, p.tick()))
	}
}

// accepte : le retrait du résultat de m est accepté, le match redevient en cours.
func (p *meneur) accepte(m *tournoi.Match) {
	p.t.Helper()
	if err := p.apply(tournoi.ResultWithdrawnEvent(m.ID, p.tick())); err != nil {
		p.t.Fatalf("retrait de %s refusé : %v", m.ID, err)
	}
	if m.Status != tournoi.Running || m.Winner != "" || !m.End.IsZero() {
		p.t.Fatalf("match %s après retrait : %+v", m.ID, m)
	}
}

// refuse : le retrait du résultat de m est refusé pour cette raison, sans rien toucher.
func (p *meneur) refuse(m *tournoi.Match, reason string) *tournoi.WithdrawalRefusal {
	p.t.Helper()
	avant := *m
	err := p.apply(tournoi.ResultWithdrawnEvent(m.ID, p.tick()))
	refusé(p.t, err, reason)
	if *m != avant {
		p.t.Fatalf("un retrait refusé a touché %s : %+v", m.ID, m)
	}
	return err.(*tournoi.WithdrawalRefusal)
}

// TestRetraitServiDemiJouee : la demi-finale jouée par le vainqueur du quart a lu son
// résultat ; annuler la demie rend le retrait possible.
func TestRetraitServiDemiJouee(t *testing.T) {
	st, now := tableauDe8(t, 2)
	quart := matchsPar(st, tournoi.LabelQuarterFinal)[0]
	var demie *tournoi.Match
	for _, m := range matchsPar(st, tournoi.LabelSemiFinal) {
		if m.Has(quart.Winner) {
			demie = m
		}
	}
	if demie == nil || demie.Status != tournoi.Finished {
		t.Fatalf("demi-finale jouée du vainqueur introuvable : %+v", demie)
	}
	err := st.Apply(tournoi.ResultWithdrawnEvent(quart.ID, now))
	refusé(t, err, tournoi.RefusalLaterMatch)
	if r := err.(*tournoi.WithdrawalRefusal); r.Since != demie.ID || r.Player != quart.Winner {
		t.Errorf("refus %+v : attendu la demie %s de %s", r, demie.ID, quart.Winner)
	}
	if err := st.Apply(tournoi.CancelEvent(demie.ID, now)); err != nil {
		t.Fatal(err)
	}
	if err := st.Apply(tournoi.ResultWithdrawnEvent(quart.ID, now)); err != nil {
		t.Fatalf("retrait refusé après l'annulation de la demie : %v", err)
	}
}

// TestRetraitServiRondeSuisse : un appariement de la ronde suivante lit le classement entier,
// même un match entre deux autres joueurs.
func TestRetraitServiRondeSuisse(t *testing.T) {
	p := nouveauMeneur(t, tournoi.Config{Name: "S", Phases: []tournoi.PhaseConfig{
		{Kind: tournoi.KindSwissRounds, Length: 5, Rounds: 3}}}, 8)
	r1 := p.vague(0)
	p.solde(r1)
	if !p.une(tournoi.ActStartMatch, 0) {
		t.Fatal("aucun match de ronde 2 proposé")
	}
	r2 := p.st.Running()[0]
	for _, m := range r1 {
		if m.Has(r2.A) || m.Has(r2.B) {
			continue
		}
		if r := p.refuse(m, tournoi.RefusalLaterMatch); r.Since != r2.ID || r.Player != "" {
			t.Errorf("refus %+v : attendu le match %s, sans joueur", r, r2.ID)
		}
		return
	}
	t.Fatal("aucun match de ronde 1 étranger au premier match de ronde 2")
}

// TestRetraitServiExemption : l'exemption de la ronde suivante est attribuée sur le classement
// que le résultat a fait.
func TestRetraitServiExemption(t *testing.T) {
	p := nouveauMeneur(t, tournoi.Config{Name: "B", Phases: []tournoi.PhaseConfig{
		{Kind: tournoi.KindSwissRounds, Length: 5, Rounds: 3}}}, 5)
	r1 := p.vague(0)
	p.solde(r1)
	if !p.une(tournoi.ActBye, 0) {
		t.Fatal("aucune exemption proposée en ronde 2")
	}
	if len(p.st.Running()) != 0 {
		t.Fatal("la ronde 2 ne devait s'ouvrir que par l'exemption")
	}
	if r := p.refuse(r1[0], tournoi.RefusalLaterBye); r.Round != 2 || r.Player == "" {
		t.Errorf("refus %+v : attendu l'exempté de la ronde 2", r)
	}
}

// TestRetraitServiJoueurRetire : un joueur retiré, immédiatement après le match ou par un
// retrait différé pris à sa fin, ne rejoue pas un match rouvert.
func TestRetraitServiJoueurRetire(t *testing.T) {
	for _, différé := range []bool{true, false} {
		p := nouveauMeneur(t, tournoi.Config{Name: "W", Phases: []tournoi.PhaseConfig{
			{Kind: tournoi.KindSwissLives, Length: 5}}}, 4)
		m := p.vague(0)[0]
		partant := m.A
		if différé {
			p.doit(tournoi.PlayerWithdrawnAfterCurrentEvent(partant, p.tick()))
		}
		p.solde([]*tournoi.Match{m})
		if !différé {
			p.doit(tournoi.PlayerWithdrawnEvent(partant, p.tick()))
		}
		if r := p.refuse(m, tournoi.RefusalPlayerWithdrawn); r.Player != partant {
			t.Errorf("différé=%v : refus %+v, attendu %s", différé, r, partant)
		}
		if !p.st.Withdrawn[partant] || p.st.WithdrawAfter[partant] {
			t.Fatalf("différé=%v : le retrait du joueur a bougé", différé)
		}
	}
}

// TestRetraitServiConsolante : une phase latérale ouverte, ou abandonnée, a pris les perdants
// de sa ronde source : leurs résultats ne se retirent plus. Avant son ouverture rien n'en
// dépend ; ses propres résultats se retirent pendant qu'elle se joue.
func TestRetraitServiConsolante(t *testing.T) {
	for nom, cfg := range map[string]tournoi.Config{"source suisse": consoSuisse(), "source tableau": consoTableau()} {
		for _, abandon := range []bool{false, true} {
			t.Run(nom, func(t *testing.T) {
				p := nouveauMeneur(t, cfg, 8)
				r1 := p.vague(0)
				p.solde(r1)
				p.accepte(r1[0])
				p.solde(r1[:1])
				geste := tournoi.ActOpenSidePhase
				if abandon {
					geste = tournoi.ActWaiveSidePhase
				}
				if !p.une(geste, 1) {
					t.Fatalf("%s non proposé", geste)
				}
				if r := p.refuse(r1[1], tournoi.RefusalSidePhaseOpened); r.SidePhase != 1 {
					t.Errorf("refus %+v : attendu la phase latérale 1", r)
				}
				if abandon {
					return
				}
				c := p.vague(1)
				if len(c) == 0 {
					t.Fatal("aucun match de consolante lancé")
				}
				p.solde(c[:1])
				p.accepte(c[0])
			})
		}
	}
}

// TestRetraitServiParFormat : dans chaque format, un résultat dont rien n'est encore sorti se
// retire ; dès qu'un de ses joueurs rejoue, il ne se retire plus.
func TestRetraitServiParFormat(t *testing.T) {
	formats := []struct {
		nom string
		ph  tournoi.PhaseConfig
	}{
		{"élimination", tournoi.PhaseConfig{Kind: tournoi.KindBracket, Length: 5}},
		{"consolante, dernière chance, double élimination", tournoi.PhaseConfig{Kind: tournoi.KindBracket, Length: 5,
			Consolation: true, LastChance: true, Reconciliation: true}},
		{"suisse par rondes", tournoi.PhaseConfig{Kind: tournoi.KindSwissRounds, Length: 5, Rounds: 3}},
		{"suisse continu", tournoi.PhaseConfig{Kind: tournoi.KindSwissLives, Length: 5}},
		{"suisse à vies par rondes", tournoi.PhaseConfig{Kind: tournoi.KindSwissLives, Length: 5, Mode: "rounds"}},
	}
	for _, f := range formats {
		t.Run(f.nom, func(t *testing.T) {
			p := nouveauMeneur(t, tournoi.Config{Name: "F", Phases: []tournoi.PhaseConfig{f.ph}}, 8)
			v1 := p.vague(0)
			if len(v1) == 0 {
				t.Fatal("aucun match lancé")
			}
			p.solde(v1)
			p.accepte(v1[0])
			p.solde(v1[:1])
			p.vague(0)
			rejoue := map[tournoi.PlayerID]bool{}
			for _, m := range p.st.Running() {
				rejoue[m.A], rejoue[m.B] = true, true
			}
			for _, m := range v1 {
				if rejoue[m.A] || rejoue[m.B] {
					p.refuse(m, tournoi.RefusalLaterMatch)
					return
				}
			}
			t.Fatal("aucun joueur de la première vague ne rejoue")
		})
	}
}

// TestRetraitServiSeRejoue : un journal qui porte un retrait de version 3 accepté sous la règle
// d'alors, puis des retraits de la version courante, se rejoue à l'identique.
func TestRetraitServiSeRejoue(t *testing.T) {
	p := nouveauMeneur(t, consoTableau(), 8)
	r1 := p.vague(0)
	p.solde(r1)
	p.accepte(r1[0]) // version courante, rien n'en dépend
	p.solde(r1[:1])
	p.vague(0)
	var quart *tournoi.Match
	for _, m := range r1 {
		for _, r := range p.st.Running() {
			if r.Has(m.Winner) {
				quart = m
			}
		}
	}
	if quart == nil {
		t.Fatal("aucun quart n'alimente une demi-finale lancée")
	}
	p.refuse(quart, tournoi.RefusalLaterMatch)
	p.doit(v3(tournoi.ResultWithdrawnEvent(quart.ID, p.tick())))
	if !p.une(tournoi.ActCancelMatch, 0) {
		t.Fatal("annulation de la demie non proposée")
	}
	p.solde([]*tournoi.Match{quart})
	p.une(tournoi.ActOpenSidePhase, 1)
	c := p.vague(1)
	p.solde(c)
	p.accepte(c[0])

	data, err := json.Marshal(p.j)
	if err != nil {
		t.Fatal(err)
	}
	var relu tournoi.Journal
	if err := json.Unmarshal(data, &relu); err != nil {
		t.Fatal(err)
	}
	rejoue, err := tournoi.Replay(relu)
	if err != nil {
		t.Fatal(err)
	}
	vivant, _ := json.Marshal(p.st)
	dérivé, _ := json.Marshal(rejoue)
	if string(vivant) != string(dérivé) {
		t.Fatalf("état rejoué différent de l'état vivant :\n%s\n%s", vivant, dérivé)
	}
}
