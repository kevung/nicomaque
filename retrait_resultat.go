package tournoi

import (
	"fmt"
	"time"
)

// Le retrait d'un résultat saisi : le match redevient en cours, comme si rien n'avait été saisi.
//
// Le retrait n'est permis que tant que le résultat n'a eu aucun effet en aval. Le moteur ne
// sait pas toujours dire ce qui en dépend — un appariement suisse lit le classement entier — et
// un match en cours ne se « répare » pas comme un résultat faux : il n'a pas de vainqueur à
// corriger. La règle est donc large et sûre : refus dès qu'un match, une exemption ou une
// ouverture de phase a pu lire ce résultat, ou qu'un joueur du match a quitté le tournoi (le
// moteur ne sait pas réinscrire un retiré, et un retrait différé pris à ce résultat lui est
// attaché). Le directeur annule d'abord ces matchs (match_cancelled), ou corrige le résultat
// (result_corrected), dont la réparation est proposée.

// sourceRound : la ronde de m au sens de ConsolationSource — sa ronde suisse, ou son tour dans
// le tableau principal ; 0 sinon.
func (s *State) sourceRound(m *Match) int {
	if m.Round > 0 {
		return m.Round
	}
	ph := s.phaseOf(m.Phase)
	if ph == nil {
		return 0
	}
	if sec := ph.section(secMain); sec != nil {
		for r, idx := range sec.Rounds {
			for _, i := range idx {
				if sec.Matches[i].MatchID == m.ID {
					return r + 1
				}
			}
		}
	}
	return 0
}

// withdrawalBlocker : pourquoi le résultat de m ne se retire plus, ou nil.
func (s *State) withdrawalBlocker(m *Match) error {
	ph := s.phaseOf(m.Phase)
	switch {
	case ph == nil:
		return fmt.Errorf("match %s : phase %d inconnue", m.ID, m.Phase)
	case ph.Side && (!ph.Opened || ph.Waived):
		return fmt.Errorf("match %s : phase latérale %d close", m.ID, m.Phase)
	case !ph.Side && m.Phase != s.Current:
		return fmt.Errorf("match %s d'une phase close", m.ID)
	}
	if s.Withdrawn[m.A] || s.Withdrawn[m.B] {
		return fmt.Errorf("match %s : un de ses joueurs a quitté le tournoi depuis", m.ID)
	}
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
		if (o.Phase == m.Phase && m.Round > 0 && o.Round > m.Round) ||
			(after && (o.Has(m.A) || o.Has(m.B))) {
			return fmt.Errorf("match %s : le match %s lancé depuis a pu dépendre de son résultat", m.ID, o.ID)
		}
	}
	if m.Round > 0 {
		for _, rs := range ph.ByeRounds {
			for _, r := range rs {
				if r > m.Round {
					return fmt.Errorf("match %s : une exemption de la ronde %d a pu dépendre de son résultat", m.ID, r)
				}
			}
		}
	}
	r := s.sourceRound(m)
	for k, c := range s.Config.Phases {
		if !c.Side() || c.ConsolationOf.Phase != m.Phase || c.ConsolationOf.Round != r {
			continue
		}
		if side := s.phaseOf(k); side != nil && (side.Opened || side.Waived) {
			return fmt.Errorf("match %s : la phase latérale %d a pris ses entrants de cette ronde", m.ID, k)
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
	if err := s.withdrawalBlocker(m); err != nil {
		return err
	}
	m.Status, m.End, m.Winner, m.ScoreA, m.ScoreB, m.Forfeit = Running, time.Time{}, "", 0, 0, false
	avant := s.aliveInSwiss()
	s.recompute()
	s.noteRevived(avant)
	return nil
}
