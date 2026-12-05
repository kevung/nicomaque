package tournoi

import (
	"fmt"
	"time"
)

// Le retrait d'un résultat saisi : le match redevient en cours, comme si rien n'avait été saisi.
//
// Le retrait n'est permis que tant que le résultat n'a pu engendrer aucun match. Le moteur ne
// sait pas toujours dire lequel des matchs suivants en dépend — un appariement suisse lit le
// classement entier — et un match en cours ne se « répare » pas comme un résultat faux : il n'a
// pas de vainqueur à corriger. La règle est donc large et sûre : refus dès qu'un match lancé
// depuis a pu lire ce résultat. Le directeur annule d'abord ces matchs (match_cancelled), ou
// corrige le résultat (result_corrected), dont la réparation est proposée.

// withdrawalBlocker renvoie le match lancé depuis m qui a pu dépendre de son résultat, ou nil :
// un match ultérieur d'un des deux joueurs, ou un match d'une ronde suisse ultérieure de la phase.
func (s *State) withdrawalBlocker(m *Match) *Match {
	after := false
	for _, id := range s.MatchOrder {
		o := s.Matches[id]
		if o == m {
			after = true
			continue
		}
		if o == nil || o.Status == Cancelled {
			continue
		}
		if o.Phase > m.Phase {
			return o
		}
		if o.Phase == m.Phase && m.Round > 0 && o.Round > m.Round {
			return o
		}
		if after && (o.A == m.A || o.A == m.B || o.B == m.A || o.B == m.B) {
			return o
		}
	}
	return nil
}

func (s *State) applyResultWithdrawn(ev Event) error {
	m, ok := s.Matches[ev.MatchID]
	if !ok {
		return fmt.Errorf("match %s inconnu", ev.MatchID)
	}
	if m.Status != Finished {
		return fmt.Errorf("match %s sans résultat à retirer", ev.MatchID)
	}
	if s.Finished {
		return fmt.Errorf("tournoi clos : le rouvrir avant de retirer un résultat")
	}
	if m.Phase != s.Current {
		return fmt.Errorf("match %s d'une phase close", ev.MatchID)
	}
	if o := s.withdrawalBlocker(m); o != nil {
		return fmt.Errorf("match %s : le match %s lancé depuis a pu dépendre de son résultat", ev.MatchID, o.ID)
	}
	m.Status, m.End, m.Winner, m.ScoreA, m.ScoreB, m.Forfeit = Running, time.Time{}, "", 0, 0, false
	avant := s.aliveInSwiss()
	s.recompute()
	s.noteRevived(avant)
	return nil
}
