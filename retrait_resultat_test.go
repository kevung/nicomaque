package tournoi_test

import (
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
	if r := rejoue.Matches[m.ID]; r.Status != tournoi.Running || r.Winner != "" {
		t.Fatalf("match rejoué : %+v", r)
	}
}
