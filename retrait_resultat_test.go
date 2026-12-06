package tournoi_test

import (
	"errors"
	"math/rand"
	"testing"
	"time"

	tournoi "github.com/kevung/nicomaque"
	"github.com/kevung/nicomaque/sim"
)

// TestRetraitResultatTableau : retirer le résultat d'un quart déjà suivi d'une demi-finale rend
// le quart en cours, signale la demi lancée sans source et en propose l'annulation.
func TestRetraitResultatTableau(t *testing.T) {
	st, now := tableauDe8(t, 2)
	q := matchsPar(st, tournoi.LabelQuarterFinal)[0]
	now = now.Add(time.Hour)
	if err := st.Apply(tournoi.ResultWithdrawnEvent(q.ID, now)); err != nil {
		t.Fatal(err)
	}
	if q.Status != tournoi.Running || q.Winner != "" || q.ScoreA != 0 || !q.End.IsZero() {
		t.Fatalf("quart après retrait : %+v", q)
	}
	var vu bool
	for _, w := range st.Warnings {
		if w.Code == tournoi.WarnBracketSourceUnplayed {
			vu = true
		}
	}
	if !vu {
		t.Fatalf("avertissement attendu, reçu %v", st.Warnings)
	}
	ann := annulations(st.ProposeAt(now))
	if len(ann) != 1 || st.Matches[ann[0].Match].Label.Kind != tournoi.LabelSemiFinal {
		t.Fatalf("attendu l'annulation de la demi-finale, reçu %v", ann)
	}
	ev, err := st.EventFromAction(ann[0], now)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Apply(ev); err != nil {
		t.Fatal(err)
	}
	if len(st.Warnings) != 0 {
		t.Errorf("l'avertissement devrait tomber après l'annulation : %v", st.Warnings)
	}
	// Le quart se saisit de nouveau comme un résultat ordinaire.
	if err := st.Apply(tournoi.ResultEvent(q.ID, q.B, 2, q.Length, now)); err != nil {
		t.Fatal(err)
	}
}

// TestRetraitResultatRefus : un match en cours n'a pas de résultat à retirer ; le retrait est
// un événement du journal, que le rejeu reproduit.
func TestRetraitResultatRefus(t *testing.T) {
	st, now := tableauDe8(t, 1)
	q := matchsPar(st, tournoi.LabelQuarterFinal)[0]
	if err := st.Apply(tournoi.ResultWithdrawnEvent(q.ID, now)); err != nil {
		t.Fatal(err)
	}
	if err := st.Apply(tournoi.ResultWithdrawnEvent(q.ID, now)); err == nil {
		t.Fatal("retirer deux fois le même résultat devrait être refusé")
	}
	if err := st.Apply(tournoi.ResultWithdrawnEvent("inconnu", now)); err == nil {
		t.Fatal("match inconnu accepté")
	}
}

// TestRetraitResultatJoueurRetire : le résultat d'un joueur retiré du tournoi ne se retire pas,
// le match rendu en cours n'aurait plus d'issue.
func TestRetraitResultatJoueurRetire(t *testing.T) {
	st, now := tableauDe8(t, 1)
	q := matchsPar(st, tournoi.LabelQuarterFinal)[0]
	if err := st.Apply(tournoi.PlayerWithdrawnEvent(q.Loser(), now)); err != nil {
		t.Fatal(err)
	}
	refusé(t, st.Apply(tournoi.ResultWithdrawnEvent(q.ID, now)), tournoi.RefusalPlayerWithdrawn)
}

// refusé vérifie que err est un WithdrawalRefusal de la raison attendue.
func refusé(t *testing.T, err error, reason string) {
	t.Helper()
	var r *tournoi.WithdrawalRefusal
	if !errors.As(err, &r) || r.Reason != reason {
		t.Fatalf("retrait : %v, attendu le refus %q", err, reason)
	}
}

// TestRetraitResultatTournoiClos : le classement final est figé, le retrait est refusé.
func TestRetraitResultatTournoiClos(t *testing.T) {
	st, now := tableauDe8(t, 1)
	joueLeTournoi(t, st)
	if !st.Finished {
		t.Fatal("le tournoi devrait être clos")
	}
	finale := matchsPar(st, tournoi.LabelFinal)[0]
	refusé(t, st.Apply(tournoi.ResultWithdrawnEvent(finale.ID, now)), tournoi.RefusalTournamentClosed)
}

// TestRetraitResultatJoueurOccupe : le vainqueur du quart joue déjà sa demi-finale ; le retrait
// le mettrait dans deux matchs en cours.
func TestRetraitResultatJoueurOccupe(t *testing.T) {
	st, now := tableauDe8(t, 1)
	for _, a := range st.ProposeAt(now) {
		if a.Kind != tournoi.ActStartMatch {
			continue
		}
		ev, err := st.EventFromAction(a, now)
		if err != nil {
			t.Fatal(err)
		}
		if err := st.Apply(ev); err != nil {
			t.Fatal(err)
		}
	}
	if len(st.Running()) == 0 {
		t.Fatal("aucune demi-finale lancée")
	}
	demie := st.Running()[0]
	for _, q := range matchsPar(st, tournoi.LabelQuarterFinal) {
		if demie.Has(q.Winner) {
			refusé(t, st.Apply(tournoi.ResultWithdrawnEvent(q.ID, now)), tournoi.RefusalPlayerBusy)
			return
		}
	}
	t.Fatal("aucun quart n'alimente la demi-finale lancée")
}

// TestRetraitResultatPhaseClose : les poules ont transmis leurs qualifiés au tableau ; le
// résultat d'un match de poule ne se retire plus.
func TestRetraitResultatPhaseClose(t *testing.T) {
	now := time.Date(2026, 9, 7, 10, 0, 0, 0, time.UTC)
	st, _, err := tournoi.New(tournoi.Config{Name: "T", Phases: []tournoi.PhaseConfig{
		{Kind: tournoi.KindRoundRobin, Length: 7, GroupSize: 4, Qualifiers: 2},
		{Kind: tournoi.KindBracket, Length: 9}}}, 5, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range sim.Champ(8, 6, 2, 2, 10, rand.New(rand.NewSource(5))) {
		if err := st.Apply(tournoi.PlayerAddedEvent(p, now)); err != nil {
			t.Fatal(err)
		}
	}
	joueLeTournoi(t, st)
	if err := st.Apply(tournoi.ReopenedEvent(now)); err != nil {
		t.Fatal(err)
	}
	var poule *tournoi.Match
	for _, id := range st.MatchOrder {
		if m := st.Matches[id]; m.Phase == 0 && m.Status == tournoi.Finished {
			poule = m
			break
		}
	}
	if poule == nil || st.Current == 0 {
		t.Fatalf("poules non jouées ou pas de passage (phase courante %d)", st.Current)
	}
	refusé(t, st.Apply(tournoi.ResultWithdrawnEvent(poule.ID, now)), tournoi.RefusalPhaseClosed)
}
