package policydiff

func findingLess(left, right Finding) bool {
	if left.Side != right.Side {
		return left.Side == SideBase
	}
	if left.Code.String() != right.Code.String() {
		return left.Code.String() < right.Code.String()
	}
	leftPath, leftLine, leftColumn := findingLocationKey(left)
	rightPath, rightLine, rightColumn := findingLocationKey(right)
	if leftPath != rightPath {
		return leftPath < rightPath
	}
	if leftLine != rightLine {
		return leftLine < rightLine
	}
	if leftColumn != rightColumn {
		return leftColumn < rightColumn
	}
	return left.Message.String() < right.Message.String()
}

func findingLocationKey(finding Finding) (string, int, int) {
	if finding.Location == nil {
		return "", 0, 0
	}
	return finding.Location.Path.String(), finding.Location.Line, finding.Location.Column
}

func changeLess(left, right Change) bool {
	if entityRank(left.Entity) != entityRank(right.Entity) {
		return entityRank(left.Entity) < entityRank(right.Entity)
	}
	if left.Identity != right.Identity {
		return left.Identity < right.Identity
	}
	return left.Action < right.Action
}

func entityRank(entity EntityType) int {
	switch entity {
	case EntityLimits:
		return 0
	case EntityContexts:
		return 1
	case EntityComponent:
		return 2
	case EntityRule:
		return 3
	case EntityAllowEntry:
		return 4
	case EntityCapability:
		return 5
	case EntityException:
		return 6
	default:
		return 7
	}
}
