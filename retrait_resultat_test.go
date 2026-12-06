package tournoi_test

import (
	"testing"
	"time"

	tournoi "github.com/kevung/nicomaque"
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
	if err := st.Apply(tournoi.ResultWithdrawnEvent(q.ID, now)); err == nil {
		t.Fatal("retrait accepté pour un joueur retiré")
	}
}
