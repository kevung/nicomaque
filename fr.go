package tournoi

import (
	"fmt"

	"github.com/kevung/nicomaque/rules"
)

// Rendu français des codes (codes.go). C'est le seul endroit du moteur où une phrase destinée
// à un humain est écrite. Il sert la console tournoi-td, la démo et le paquet render ; un
// logiciel hôte multilingue ignore ce fichier et traduit les codes lui-même.

// String rend un libellé en français.
func (l Label) String() string {
	sub := ""
	if l.Sub != nil {
		sub = l.Sub.String()
	}
	switch l.Kind {
	case LabelNone:
		return ""
	case LabelSwissGroup:
		return fmt.Sprintf("%d défaite(s), match %d", l.Losses, l.Match)
	case LabelRound:
		return fmt.Sprintf("Ronde %d", l.N)
	case LabelRematch:
		return "Rematch"
	case LabelCrossed:
		return "Match croisé"
	case LabelBracketRound:
		return fmt.Sprintf("Tour %d", l.N)
	case LabelFinal:
		return "Finale"
	case LabelSemiFinal:
		return "Demi-finale"
	case LabelQuarterFinal:
		return "Quart de finale"
	case LabelMainDraw:
		return "Principal, " + sub
	case LabelConsolationRound:
		return fmt.Sprintf("Consolante tour %d", l.N)
	case LabelConsolationFinal:
		return "Finale consolante"
	case LabelLastChance:
		if sub == "" {
			return "Dernière chance, tour 1"
		}
		return "Dernière chance, " + sub
	case LabelGrandFinal:
		return "Grande finale"
	case LabelGrandFinalRecharge:
		return "Grande finale (recharge)"
	case LabelOpening:
		return "Ouverture"
	case LabelWinnersMatch:
		return "Match des gagnants"
	case LabelLosersMatch:
		return "Match des perdants"
	case LabelDecider:
		return "Match décisif"
	case LabelSingleMatch:
		return "Match"
	case LabelSingleElim:
		return "Élimination directe"
	case LabelInBlock:
		return fmt.Sprintf("Bloc %d, %s : %s", l.N, sectionName(l.Section), sub)
	case LabelPoolRound:
		return fmt.Sprintf("Poule, ronde %d", l.N)
	case LabelInSection:
		return fmt.Sprintf("%s, %s", sectionName(l.Section), sub)
	case LabelBarrage:
		return "Barrage " + barrageDe(l.Section)
	case LabelBarrageCross:
		return "Barrage " + barrageDe(l.Section) + " (croisé)"
	case LabelDrawPools:
		return fmt.Sprintf("%d poules", l.N)
	case LabelDrawBarrage:
		return fmt.Sprintf("Barrage %s : %d joueurs pour %d place(s)", barrageDe(l.Section), l.Players, l.Spots)
	case LabelRepechage:
		if l.Players > 1 {
			return fmt.Sprintf("Repêchage %s (%d ex æquo, au choix)", sectionName(l.Section), l.Players)
		}
		return "Repêchage " + sectionName(l.Section)
	case LabelDrawBracket:
		if sub != "" {
			return fmt.Sprintf("%s : tableau de %d places", sub, l.N)
		}
		return fmt.Sprintf("Tableau de %d places", l.N)
	case LabelDrawBlock:
		return fmt.Sprintf("Bloc %d : %d groupes", l.N, l.Players)
	case LabelPhase:
		return l.Text
	case LabelPoolName:
		return "poule " + l.Text
	case LabelBarrageName:
		return "Barrage " + sub
	case LabelSectionMain:
		return "Principal"
	case LabelSectionConso:
		return "Consolante"
	case LabelSectionLast:
		return "Dernière chance"
	case LabelSectionFinals:
		return "Grande finale"
	}
	return string(l.Kind)
}

// SectionName rend le nom interne d'une section en français. Exportée parce que le paquet
// render en a besoin : un nom de section est un identifiant, et le traduire est le travail du
// Labeler de l'hôte — French() délègue ici.
func SectionName(name string) string { return sectionName(name) }

// sectionName rend le nom interne d'une section en français. Les noms de tableau sont des
// identifiants ASCII ; les poules portent leur lettre.
func sectionName(name string) string {
	switch name {
	case "":
		return ""
	case secMain:
		return "principal"
	case secConso:
		return "consolante"
	case secLast:
		return "dernière chance"
	case secGrandFinal:
		return "grande finale"
	}
	if letter, ok := poolLetter(name); ok {
		return "poule " + letter
	}
	if name == rules.FinalBarrageName {
		return "barrage final"
	}
	if letter, ok := barragePoolLetter(name); ok {
		return "barrage poule " + letter
	}
	return name
}

// barrageDe : ce que départage un barrage — sa poule, ou « final » entre premiers de poule.
func barrageDe(section string) string {
	if section == rules.FinalBarrageName {
		return "final"
	}
	return sectionName(section)
}

// String rend une note de classement en français.
func (n Note) String() string {
	sub := ""
	if n.Sub != nil {
		sub = n.Sub.String()
	}
	switch n.Kind {
	case NoteNone:
		return ""
	case NoteWinner:
		return "vainqueur"
	case NoteFinalist:
		return "finaliste"
	case NoteAlive:
		return fmt.Sprintf("en vie (%d vies)", n.Lives)
	case NoteRecord:
		out := fmt.Sprintf("%d victoires, %d défaites", n.Wins, n.Losses)
		if n.Byes > 0 {
			out += fmt.Sprintf(", %d exemptions", n.Byes)
		}
		if n.HalfByes > 0 {
			out += fmt.Sprintf(", %d demi-exemptions", n.HalfByes)
		}
		if n.PointDiff != 0 {
			out += fmt.Sprintf(", écart %+d", n.PointDiff)
		}
		if n.PointsScored != 0 {
			out += fmt.Sprintf(", %d points marqués", n.PointsScored)
		}
		if n.Buchholz != 0 {
			out += fmt.Sprintf(", Buchholz %d", n.Buchholz)
		}
		return out
	case NoteForfeit:
		return "forfait"
	case NoteWithdrawn:
		if n.Section != "" && n.Sub == nil { // poule : le parcours est un nombre de victoires
			return fmt.Sprintf("retiré (%s, %d victoires)", sectionName(n.Section), n.Wins)
		}
		if n.Section != "" {
			return fmt.Sprintf("retiré (%s, %s)", sectionName(n.Section), sub)
		}
		return fmt.Sprintf("retiré (%d victoires, %d défaites)", n.Wins, n.Losses)
	case NoteRunning:
		return "en cours"
	case NoteAwaitingDraw:
		return "en attente du tirage"
	case NoteUnranked:
		return "non classé"
	case NoteWaived:
		return "consolante abandonnée"
	case NoteSectionExit:
		return fmt.Sprintf("%s, %s", sectionName(n.Section), sub)
	case NoteSectionWinner:
		return "vainqueur " + sectionName(n.Section)
	case NotePoolRecord:
		s := fmt.Sprintf("%s, %d victoires", sectionName(n.Section), n.Wins)
		if n.Qualified {
			s += ", qualifié"
		}
		return s
	}
	return string(n.Kind)
}

// String rend une raison d'attente en français.
func (r ReasonCode) String() string {
	switch r {
	case ReasonNone:
		return ""
	case ReasonMatchesRunning:
		return "matchs en cours"
	case ReasonNoPairing:
		return "aucun appariement possible"
	case ReasonManual:
		return "appariement manuel : au directeur de poser les matchs"
	case ReasonWaitingBatch:
		return "appariement au prochain lot"
	case ReasonWaitingTable:
		return "aucune table libre"
	case ReasonPlayerUnavailable:
		return "joueur indisponible"
	case ReasonPlayerBusy:
		return "joueur occupé dans une autre épreuve"
	}
	return string(r)
}

// String rend le statut d'un joueur en français (« est-ce que je joue ? »), sans son nom. Les
// phases sont numérotées à partir de 1 : leur nom est dans la configuration, que l'hôte a.
func (p PlayerStatus) String() string {
	où := func() string {
		if p.Section == "" {
			return p.Label.String()
		}
		return sectionName(p.Section) + ", " + p.Label.String()
	}
	switch p.Kind {
	case StatusPlaying:
		if p.Section != "" {
			return "en jeu — " + où()
		}
		return "en jeu"
	case StatusBye:
		return fmt.Sprintf("exempté — entre au tour %d (%s)", p.Round, où())
	case StatusQualified:
		return fmt.Sprintf("qualifié — phase %d", p.Phase+1)
	case StatusUndecided:
		return fmt.Sprintf("en attente — la phase %d n'est pas encore fixée", p.Phase+1)
	case StatusEliminated:
		return "éliminé"
	case StatusWinner:
		return "vainqueur"
	case StatusWithdrawn:
		return "retiré"
	case StatusNotEntered:
		return "inscrit, pas encore engagé"
	}
	return string(p.Kind)
}

// String rend une information en français.
func (i Info) String() string {
	switch i.Code {
	case InfoEntersAt:
		if i.Section != "" {
			return fmt.Sprintf("%s entre en %s (phase %d)", i.Player, sectionName(i.Section), i.Phase+1)
		}
		return fmt.Sprintf("%s entre à la phase %d : %s", i.Player, i.Phase+1, i.Label.String())
	case InfoNoEntry:
		return fmt.Sprintf("%s est inscrit mais aucune phase ne l'admet", i.Player)
	}
	return string(i.Code)
}

// String rend un avertissement en français.
func (w Warning) String() string {
	switch w.Code {
	case WarnBracketWrongPlayers:
		return fmt.Sprintf("match %s (%s %s) : joueurs %s/%s mais le tableau attend %s/%s",
			w.Match, sectionName(w.Section), w.Label.String(), w.A, w.B, w.ExpectedA, w.ExpectedB)
	case WarnBracketSourceUnplayed:
		return fmt.Sprintf("match %s (%s %s) : joueurs %s/%s lancés avant qu'un match qui les désigne ait un résultat",
			w.Match, sectionName(w.Section), w.Label.String(), w.A, w.B)
	case WarnScoreOverLength:
		return fmt.Sprintf("match %s : score %d-%d au-delà de la longueur %d", w.Match, w.ScoreA, w.ScoreB, w.Length)
	case WarnEndsInBreak:
		if w.Match == "" {
			return "le match rencontrerait une pause"
		}
		return fmt.Sprintf("match %s : la fin attendue tombe pendant une pause", w.Match)
	case WarnSlowMatch:
		return fmt.Sprintf("match %s : durée au-delà de l'attendu", w.Match)
	case WarnTableShared:
		if w.Match == "" {
			return "deux matchs en cours sur la même table"
		}
		return fmt.Sprintf("table %d : %s et %s y sont en cours tous les deux", w.Table, w.Other, w.Match)
	case WarnCorrectionEliminatesRunning:
		return fmt.Sprintf("match %s : %s n'a plus de vie depuis une correction, et joue encore", w.Match, w.Player)
	case WarnBarrageStale:
		return fmt.Sprintf("%s : une correction a changé les ex æquo de la poule, le barrage reste celui du tirage", sectionName(w.Section))
	case WarnConsolationNotLoser:
		return fmt.Sprintf("%s n'a plus perdu la ronde source depuis une correction, et reste dans la consolante %s", w.Player, w.Section)
	case WarnConsolationMissing:
		return fmt.Sprintf("%s a perdu la ronde source depuis une correction, sans être entré dans la consolante %s", w.Player, w.Section)
	case WarnCorrectionRevives:
		return fmt.Sprintf("%s retrouve une vie après une correction : de nouveau appariable", w.Player)
	}
	return string(w.Code)
}

// PhaseName rend le nom d'une phase : celui que le TD a saisi, sinon le défaut du format.
// Validate ne remplit plus Name, pour qu'un hôte multilingue puisse fabriquer le sien.
func PhaseName(p PhaseConfig) string {
	if p.Name != "" {
		return p.Name
	}
	switch p.Kind {
	case KindSwissLives:
		return fmt.Sprintf("Suisse %d vies", p.Lives)
	case KindSwissRounds:
		return fmt.Sprintf("Suisse en %d rondes", p.Rounds)
	case KindManual:
		return "Appariement manuel"
	case KindLivesBracket:
		return "Tableau final"
	case KindGSL:
		return "Blocs GSL"
	case KindBracket:
		if p.Reconciliation {
			return "Double élimination"
		}
		return "Tableau"
	case KindRoundRobin:
		return "Poules"
	}
	return p.Kind
}

func (r *WithdrawalRefusal) Error() string {
	switch r.Reason {
	case RefusalTournamentClosed:
		return fmt.Sprintf("match %s : le tournoi est clos, son résultat ne se retire plus (rouvrez-le d'abord)", r.Match)
	case RefusalPhaseClosed:
		return fmt.Sprintf("match %s : la phase %d est close, son résultat ne se retire plus", r.Match, r.Phase)
	case RefusalPlayerBusy:
		return fmt.Sprintf("match %s : %s joue un autre match, le résultat ne se retire pas tant qu'il est en cours", r.Match, r.Player)
	case RefusalPlayerWithdrawn:
		return fmt.Sprintf("match %s : %s a quitté le tournoi, le résultat ne se retire pas", r.Match, r.Player)
	case RefusalLaterMatch:
		return fmt.Sprintf("match %s : le match %s, lancé depuis, a pu dépendre de son résultat (corrigez-le plutôt)", r.Match, r.Since)
	case RefusalLaterBye:
		return fmt.Sprintf("match %s : l'exemption de %s en ronde %d a pu dépendre de son résultat (corrigez-le plutôt)", r.Match, r.Player, r.Round)
	case RefusalSidePhaseOpened:
		return fmt.Sprintf("match %s : la phase latérale %d a pris ses entrants de cette ronde (corrigez le résultat plutôt)", r.Match, r.SidePhase)
	}
	return fmt.Sprintf("match %s : retrait du résultat refusé (%s)", r.Match, r.Reason)
}
