package tournoi

import "slices"

// Le retrait d'un résultat qui a déjà servi.
//
// Un résultat a servi dès qu'un événement postérieur a pu le lire. Le moteur ne sait pas
// toujours dire ce qui en dépend — un appariement suisse lit le classement entier, une
// exemption est attribuée sur ce classement — et un match rendu en cours ne se répare pas comme
// un résultat faux : il n'a pas de vainqueur à corriger. La règle est donc large et sûre : refus
// dès qu'un match, une exemption ou une ouverture de phase latérale a pu lire ce résultat. Le
// directeur corrige alors le résultat (result_corrected), dont la réparation est proposée.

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

// servedRefusal dit si le résultat de m a déjà servi : un match lancé depuis par un de ses
// joueurs, un match d'une ronde suisse ultérieure, une exemption d'une ronde ultérieure, une
// phase latérale ouverte ou abandonnée sur sa ronde.
func (s *State) servedRefusal(m *Match) error {
	refus := func(reason string) *WithdrawalRefusal {
		return &WithdrawalRefusal{Match: m.ID, Reason: reason, Phase: m.Phase}
	}
	après := false
	for _, id := range s.MatchOrder {
		o := s.Matches[id]
		if o == m {
			après = true
			continue
		}
		if o == nil || o.Status == Cancelled {
			continue
		}
		var joueur PlayerID
		switch {
		case après && o.Has(m.A):
			joueur = m.A
		case après && o.Has(m.B):
			joueur = m.B
		case o.Phase == m.Phase && m.Round > 0 && o.Round > m.Round:
		default:
			continue
		}
		r := refus(RefusalLaterMatch)
		r.Since, r.Player = o.ID, joueur
		return r
	}
	if ph := s.phaseOf(m.Phase); ph != nil && m.Round > 0 {
		var exemptés []PlayerID
		for p := range ph.ByeRounds {
			exemptés = append(exemptés, p)
		}
		slices.Sort(exemptés) // le refus nomme toujours le même exempté
		for _, p := range exemptés {
			for _, br := range ph.ByeRounds[p] {
				if br > m.Round {
					r := refus(RefusalLaterBye)
					r.Round, r.Player = br, p
					return r
				}
			}
		}
	}
	src := s.sourceRound(m)
	for k, c := range s.Config.Phases {
		if !c.Side() || c.ConsolationOf.Phase != m.Phase || c.ConsolationOf.Round != src {
			continue
		}
		if side := s.phaseOf(k); side != nil && (side.Opened || side.Waived) {
			r := refus(RefusalSidePhaseOpened)
			r.SidePhase = k
			return r
		}
	}
	return nil
}
