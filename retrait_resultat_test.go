package tournoi_test

import (
	"encoding/json"
	"math/rand"
	"testing"
	"time"

	tournoi "github.com/kevung/nicomaque"
	"github.com/kevung/nicomaque/sim"
)

// TestRetraitRendLeMatchEnCours : le résultat retiré, le match est de nouveau en cours, sans
// vainqueur, n'engendre plus rien, et une nouvelle saisie le termine comme la première fois.
func TestRetraitRendLeMatchEnCours(t *testing.T) {
	st, now := tableauDe8(t, 1)
	m := matchsPar(st, tournoi.LabelQuarterFinal)[0]
	vainqueur := m.Winner
	now = now.Add(time.Minute)
	if err := st.Apply(tournoi.WithdrawalEvent(m.ID, now)); err != nil {
		t.Fatal(err)
	}
	if m.Status != tournoi.Running || m.Winner != "" || m.ScoreA != 0 || !m.End.IsZero() {
		t.Fatalf("match après retrait : %+v", m)
	}
	for _, a := range st.ProposeAt(now) {
		if a.Kind == tournoi.ActStartMatch && (a.A == vainqueur || a.B == vainqueur) {
			t.Fatalf("le vainqueur retiré est encore proposé : %+v", a)
		}
	}
	if err := st.Apply(tournoi.ResultEvent(m.ID, m.B, 3, m.Length, now.Add(time.Minute))); err != nil {
		t.Fatalf("nouvelle saisie refusée : %v", err)
	}
	if m.Status != tournoi.Finished || m.Winner != m.B {
		t.Fatalf("match après nouvelle saisie : %+v", m)
	}
}

// TestRetraitRefuse : rien à retirer sur un match sans résultat, ni sur un résultat dont un match
// lancé depuis a pu dépendre ; annuler ce match rend le retrait possible.
func TestRetraitRefuse(t *testing.T) {
	st, now := tableauDe8(t, 2) // quarts joués, demies jouées
	quart := matchsPar(st, tournoi.LabelQuarterFinal)[0]
	var demie *tournoi.Match
	for _, m := range matchsPar(st, tournoi.LabelSemiFinal) {
		if m.A == quart.Winner || m.B == quart.Winner {
			demie = m
		}
	}
	if demie == nil {
		t.Fatal("demi-finale du vainqueur introuvable")
	}
	if err := st.Apply(tournoi.WithdrawalEvent(quart.ID, now)); err == nil {
		t.Fatal("retrait accepté alors qu'une demi-finale en dépend")
	}
	if quart.Status != tournoi.Finished {
		t.Fatalf("un retrait refusé a touché le match : %+v", quart)
	}
	if err := st.Apply(tournoi.CancelEvent(demie.ID, now)); err != nil {
		t.Fatal(err)
	}
	if err := st.Apply(tournoi.WithdrawalEvent(quart.ID, now)); err != nil {
		t.Fatalf("retrait refusé après annulation de la demie : %v", err)
	}
	if err := st.Apply(tournoi.WithdrawalEvent(quart.ID, now)); err == nil {
		t.Fatal("second retrait accepté sur un match en cours")
	}
	if err := st.Apply(tournoi.WithdrawalEvent("M999", now)); err == nil {
		t.Fatal("retrait accepté sur un match inconnu")
	}
}

// TestRetraitRefuseApresUneRondeSuisse : un appariement de la ronde suivante lit le classement
// entier, même entre deux autres joueurs.
func TestRetraitRefuseApresUneRondeSuisse(t *testing.T) {
	now := time.Date(2026, 9, 7, 10, 0, 0, 0, time.UTC)
	st, _, err := tournoi.New(tournoi.Config{Name: "S", Phases: []tournoi.PhaseConfig{
		{Kind: tournoi.KindSwissRounds, Length: 5, Rounds: 3}}}, 3, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range sim.Champ(8, 6, 2, 2, 10, rand.New(rand.NewSource(3))) {
		if err := st.Apply(tournoi.PlayerAddedEvent(p, now)); err != nil {
			t.Fatal(err)
		}
	}
	for len(st.Running()) < 4 {
		lanceUnMatch(t, st)
	}
	ronde1 := st.Running()
	for _, m := range ronde1 {
		if err := st.Apply(tournoi.ResultEvent(m.ID, m.A, 5, 1, now)); err != nil {
			t.Fatal(err)
		}
	}
	ev := lanceUnMatch(t, st)
	for _, m := range ronde1 {
		if m.A == ev.A || m.B == ev.A || m.A == ev.B || m.B == ev.B {
			continue
		}
		if err := st.Apply(tournoi.WithdrawalEvent(m.ID, now)); err == nil {
			t.Fatalf("retrait de %s accepté après le lancement de la ronde 2", m.ID)
		}
		return
	}
	t.Fatal("aucun match de ronde 1 étranger au premier match de ronde 2")
}

// TestRetraitSeRejoue : le journal qui porte un retrait se rejoue à l'identique.
func TestRetraitSeRejoue(t *testing.T) {
	now := time.Date(2026, 9, 7, 10, 0, 0, 0, time.UTC)
	st, created, err := tournoi.New(tournoi.Config{Name: "R", Phases: []tournoi.PhaseConfig{
		{Kind: tournoi.KindBracket, Length: 5}}}, 1, now)
	if err != nil {
		t.Fatal(err)
	}
	j := tournoi.Journal{created}
	joue := func(ev tournoi.Event) {
		t.Helper()
		if err := st.Apply(ev); err != nil {
			t.Fatal(err)
		}
		j = append(j, ev)
	}
	for _, p := range sim.Champ(4, 6, 2, 2, 10, rand.New(rand.NewSource(1))) {
		joue(tournoi.PlayerAddedEvent(p, now))
	}
	for len(st.Running()) == 0 {
		a := st.ProposeAt(now)[0]
		ev, err := st.EventFromAction(a, now)
		if err != nil {
			t.Fatal(err)
		}
		joue(ev)
	}
	m := st.Running()[0]
	joue(tournoi.ResultEvent(m.ID, m.A, 5, 2, now))
	joue(tournoi.WithdrawalEvent(m.ID, now.Add(time.Minute)))
	rejoue, err := tournoi.Replay(j)
	if err != nil {
		t.Fatal(err)
	}
	vivant, _ := json.Marshal(st)
	relu, _ := json.Marshal(rejoue)
	if string(vivant) != string(relu) {
		t.Fatalf("état rejoué différent de l'état vivant :\n%s\n%s", vivant, relu)
	}
}

// meneur : un tournoi mené pas à pas, chaque événement une minute après le précédent.
type meneur struct {
	t   *testing.T
	st  *tournoi.State
	now time.Time
}

func nouveauMeneur(t *testing.T, cfg tournoi.Config, n int) *meneur {
	t.Helper()
	now := time.Date(2026, 9, 7, 10, 0, 0, 0, time.UTC)
	st, _, err := tournoi.New(cfg, 4, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range sim.Champ(n, 6, 2, 2, 10, rand.New(rand.NewSource(7))) {
		if err := st.Apply(tournoi.PlayerAddedEvent(p, now)); err != nil {
			t.Fatal(err)
		}
	}
	return &meneur{t: t, st: st, now: now}
}

func (p *meneur) apply(ev tournoi.Event) error {
	return p.st.Apply(ev)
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
		if err := p.st.Apply(ev); err != nil {
			p.t.Fatalf("%s : %v", a.Kind, err)
		}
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
		if err := p.apply(tournoi.ResultEvent(m.ID, m.A, m.Length, 0, p.tick())); err != nil {
			p.t.Fatal(err)
		}
	}
}

// retire : le retrait du résultat de m, qui doit être accepté (ok) ou refusé sans rien toucher.
func (p *meneur) retire(m *tournoi.Match, ok bool) {
	p.t.Helper()
	avant := *m
	err := p.apply(tournoi.WithdrawalEvent(m.ID, p.tick()))
	switch {
	case ok && err != nil:
		p.t.Fatalf("retrait de %s refusé : %v", m.ID, err)
	case ok && m.Status != tournoi.Running:
		p.t.Fatalf("match %s après retrait : %+v", m.ID, m)
	case !ok && err == nil:
		p.t.Fatalf("retrait de %s accepté alors que son résultat a servi", m.ID)
	case !ok && *m != avant:
		p.t.Fatalf("un retrait refusé a touché %s : %+v", m.ID, m)
	}
}

// TestRetraitParFormat : dans chaque format, un résultat dont rien n'est encore sorti se
// retire ; dès qu'un de ses joueurs rejoue, il ne se retire plus.
func TestRetraitParFormat(t *testing.T) {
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
			p.retire(v1[0], true)
			p.solde(v1[:1])
			p.vague(0)
			rejoue := map[tournoi.PlayerID]bool{}
			for _, m := range p.st.Running() {
				rejoue[m.A], rejoue[m.B] = true, true
			}
			for _, m := range v1 {
				if rejoue[m.A] || rejoue[m.B] {
					p.retire(m, false)
					return
				}
			}
			t.Fatal("aucun joueur de la première vague ne rejoue")
		})
	}
}

// TestRetraitRefuseApresUneExemptionSuisse : l'exemption de la ronde suivante est attribuée sur
// le classement que le résultat a fait.
func TestRetraitRefuseApresUneExemptionSuisse(t *testing.T) {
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
	p.retire(r1[0], false)
}

// TestRetraitEtRetraitDuJoueur : un joueur retiré (différé, pris à la fin de ce match, ou
// immédiat après lui) ne peut pas rejouer un match rouvert ; le retrait du résultat est refusé.
func TestRetraitEtRetraitDuJoueur(t *testing.T) {
	for _, différé := range []bool{true, false} {
		p := nouveauMeneur(t, tournoi.Config{Name: "W", Phases: []tournoi.PhaseConfig{
			{Kind: tournoi.KindSwissLives, Length: 5}}}, 4)
		m := p.vague(0)[0]
		partant := m.A
		if différé {
			if err := p.apply(tournoi.PlayerWithdrawnAfterCurrentEvent(partant, p.tick())); err != nil {
				t.Fatal(err)
			}
		}
		p.solde([]*tournoi.Match{m})
		if !différé {
			if err := p.apply(tournoi.PlayerWithdrawnEvent(partant, p.tick())); err != nil {
				t.Fatal(err)
			}
		}
		p.retire(m, false)
		if !p.st.Withdrawn[partant] || p.st.WithdrawAfter[partant] {
			t.Fatalf("différé=%v : le retrait du joueur a bougé", différé)
		}
	}
}

// TestRetraitConsolante : une phase latérale ouverte a pris les perdants de sa ronde source ;
// leurs résultats ne se retirent plus. Ses propres résultats se retirent comme ailleurs.
func TestRetraitConsolante(t *testing.T) {
	for nom, cfg := range map[string]tournoi.Config{"source suisse": consoSuisse(), "source tableau": consoTableau()} {
		t.Run(nom, func(t *testing.T) {
			p := nouveauMeneur(t, cfg, 8)
			r1 := p.vague(0)
			p.solde(r1)
			p.retire(r1[0], true) // consolante pas encore ouverte : rien n'en dépend
			p.solde(r1[:1])
			if !p.une(tournoi.ActOpenSidePhase, 1) {
				t.Fatal("consolante non proposée")
			}
			p.retire(r1[1], false)
			c := p.vague(1)
			if len(c) == 0 {
				t.Fatal("aucun match de consolante lancé")
			}
			p.solde(c[:1])
			p.retire(c[0], true)
		})
	}
}
