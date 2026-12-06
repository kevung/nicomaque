package tournoi

import "sort"

// La réparation d'un graphe désaccordé par une correction.
//
// Corriger un résultat de tableau après coup recalcule l'état et lève un avertissement (« match
// joué par le mauvais joueur »), mais le directeur se retrouvait devant un arbre faux, avec les
// matchs suivants déjà joués par les mauvaises personnes, et rien pour l'aider. Le moteur
// PROPOSE désormais la réparation ; il ne l'applique pas.
//
// Rien n'est appliqué d'office, et c'est la même règle que partout ailleurs : le moteur propose,
// le TD décide. Ne rien confirmer laisse l'état tel quel, avertissement compris — un directeur
// peut très bien préférer laisser le tableau tel qu'il a été joué et le noter à la main.
//
// La réparation est une ANNULATION EN SÉRIE : le match joué par les mauvais joueurs, puis tout
// ce qui en descend. Un demi-finaliste faux fait une finale fausse, même si la finale, elle,
// oppose bien les deux joueurs que le graphe attendait — elle les attendait pour de mauvaises
// raisons. Les annulations sont proposées du plus profond au moins profond : on défait le plus
// récent d'abord, comme on le ferait sur le papier.
//
// Les relances correctes ne sont pas fabriquées ici : une fois les annulations confirmées, les
// places redeviennent libres et le moteur les propose comme n'importe quel match prêt. C'est
// pourquoi elles arrivent à l'appel SUIVANT — et c'est bien ainsi : tant que le TD n'a pas
// confirmé, il n'y a rien à relancer.

// place repère un match de graphe : sa section et son rang dans celle-ci.
type place struct{ sec, i int }

// proposeRepair renvoie les annulations à confirmer pour remettre les graphes d'accord avec les
// résultats. Vide dans un tournoi mené normalement.
func (s *State) proposeRepair(ph *PhaseState) []Action {
	if len(ph.Sections) == 0 {
		return nil
	}
	// 1. Les places dont le match n'a pas été joué par les joueurs attendus.
	//
	// Cette passe tourne à CHAQUE proposition et ne trouve rien la quasi-totalité du temps :
	// elle n'alloue donc rien tant qu'il n'y a rien à réparer. Une carte allouée ici coûtait
	// plus cher que tout le reste du moteur réuni.
	var touchée map[place]bool
	for si, sec := range ph.Sections {
		for i := range sec.Matches {
			g := &sec.Matches[i]
			m := s.matchOf(g)
			if m == nil || !placeOffKey(g, m) {
				continue
			}
			if touchée == nil {
				touchée = map[place]bool{}
			}
			touchée[place{si, i}] = true
		}
	}
	if len(touchée) == 0 {
		return nil
	}
	index := map[string]int{}
	for i, sec := range ph.Sections {
		index[sec.Name] = i
	}
	// 2. Tout ce qui en descend l'est aussi : un vainqueur faux fait un match suivant faux.
	//    Point fixe, comme resolve : les sources peuvent traverser les sections (les perdants du
	//    principal alimentent la consolante).
	for changé := true; changé; {
		changé = false
		for si, sec := range ph.Sections {
			for i := range sec.Matches {
				p := place{si, i}
				if touchée[p] {
					continue
				}
				for _, src := range sec.Matches[i].Src {
					if src.Player != "" || src.From < 0 {
						continue
					}
					amont := place{si, src.From}
					if src.Section != "" {
						j, ok := index[src.Section]
						if !ok {
							continue
						}
						amont = place{j, src.From}
					}
					if touchée[amont] {
						touchée[p] = true
						changé = true
						break
					}
				}
			}
		}
	}
	// 3. Les annulations, du plus profond au moins profond.
	var places []place
	for p := range touchée {
		places = append(places, p)
	}
	sort.Slice(places, func(a, b int) bool {
		if places[a].sec != places[b].sec {
			return places[a].sec > places[b].sec
		}
		return places[a].i > places[b].i
	})
	var acts []Action
	for _, p := range places {
		sec := ph.Sections[p.sec]
		g := &sec.Matches[p.i]
		m := s.matchOf(g)
		if m == nil {
			continue
		}
		acts = append(acts, Action{Kind: ActCancelMatch, Phase: ph.Index, Section: sec.Name,
			Key: g.Key, Label: g.Label, Match: m.ID, A: m.A, B: m.B})
	}
	return acts
}

// proposeSwissRepair : dans un suisse, l'annulation des matchs en cours dont un joueur n'a plus
// de vie — une correction l'a éliminé pendant qu'il jouait (WarnCorrectionEliminatesRunning).
// Proposée comme toute réparation : le TD peut aussi laisser finir le match.
func (s *State) proposeSwissRepair(ph *PhaseState) []Action {
	if ph.Cfg.Kind != KindSwissLives {
		return nil
	}
	var acts []Action
	for _, w := range s.Warnings {
		if w.Code != WarnCorrectionEliminatesRunning {
			continue
		}
		m := s.Matches[w.Match]
		if m == nil || m.Phase != ph.Index || m.Status != Running {
			continue
		}
		if len(acts) > 0 && acts[len(acts)-1].Match == m.ID {
			continue // les deux joueurs du même match
		}
		acts = append(acts, Action{Kind: ActCancelMatch, Phase: ph.Index, Label: m.Label, Round: m.Round,
			Match: m.ID, A: m.A, B: m.B})
	}
	return acts
}

// placeOffKey dit si le match lancé à une place ne s'y accorde plus : joué par d'autres joueurs
// que ceux qu'elle attend, ou par des joueurs qu'elle ne connaît pas encore — un match qui
// l'alimente a perdu son résultat (retrait, annulation) après qu'elle a été jouée.
func placeOffKey(g *GMatch, m *Match) bool {
	if g.Players[0] == "" || g.Players[1] == "" {
		return true
	}
	return !((g.Players[0] == m.A && g.Players[1] == m.B) || (g.Players[0] == m.B && g.Players[1] == m.A))
}

// matchOf : le match joué à cette place, s'il en existe un qui compte encore.
func (s *State) matchOf(g *GMatch) *Match {
	if g.MatchID == "" {
		return nil
	}
	m := s.Matches[g.MatchID]
	if m == nil || m.Status == Cancelled {
		return nil
	}
	return m
}

// WithdrawalRefusal : le retrait du résultat de Match est refusé, parce que l'état qui en
// sortirait ne se répare pas par des annulations (Reason : RefusalTournamentClosed,
// RefusalPhaseClosed, RefusalPlayerBusy, RefusalPlayerWithdrawn ; Player pour les deux
// derniers). Seul le graphe d'une phase ouverte se répare : bracket_source_unplayed et
// l'annulation en série.
type WithdrawalRefusal struct {
	Match  MatchID  `json:"match"`
	Reason string   `json:"reason"`
	Phase  int      `json:"phase"`
	Player PlayerID `json:"player,omitempty"`
}

// Raisons d'un WithdrawalRefusal.
const (
	RefusalTournamentClosed = "tournament_closed" // le classement final est figé
	RefusalPhaseClosed      = "phase_closed"      // la phase suivante a pris ses entrants
	RefusalPlayerBusy       = "player_busy"       // un joueur du match en joue un autre
	RefusalPlayerWithdrawn  = "player_withdrawn"  // un joueur du match a quitté le tournoi
)

// withdrawalRefusal dit si le résultat de m peut être retiré. Un tournoi clos garderait un
// classement final périmé ; une phase close a déjà transmis ses qualifiés ; un joueur en
// match ailleurs se retrouverait dans deux matchs en cours ; un joueur retiré ne rejoue pas.
func (s *State) withdrawalRefusal(m *Match) error {
	refus := func(reason string, p PlayerID) error {
		return &WithdrawalRefusal{Match: m.ID, Reason: reason, Phase: m.Phase, Player: p}
	}
	if s.Finished {
		return refus(RefusalTournamentClosed, "")
	}
	if ph := s.phaseOf(m.Phase); ph != nil && (ph.Done || ph.Waived) {
		return refus(RefusalPhaseClosed, "")
	}
	for _, p := range []PlayerID{m.A, m.B} {
		if s.Withdrawn[p] {
			return refus(RefusalPlayerWithdrawn, p)
		}
		if s.busy(p) {
			return refus(RefusalPlayerBusy, p)
		}
	}
	return nil
}
