// trying to maybe run the lines in reverse, so it would then build up to get the actual
// ranges where it would result in the desired value
package main

import (
	"cmp"
	"math"
	"slices"
)

type Range struct {
	lo int
	hi int
}

// intersects two sets of ranges, and returns a boolean telling if there was an intersection
// or not
func intersect(a Range, b Range) (Range, bool) {
	lo := max(a.lo, b.lo)
	hi := min(a.hi, b.hi)
	if lo > hi {
		return Range{}, false
	}
	return Range{lo: lo, hi: hi}, true
}

func undoAdd(r Range, n int) Range {
	return Range{r.lo - n, r.hi - n}
}

func undoSubtraction(r Range, n int) Range {
	return Range{lo: n - r.hi, hi: n - r.lo}
}

func runReverseOperation(after Range, expression Expression) Range {
	if expression.operation == ADDITION {
		return undoAdd(after, expression.operand)
	}
	return undoSubtraction(after, expression.operand)
}

func getBeforeRanges(after Range, expression Expression) []Range {
	beforeRanges := make([]Range, 0)
	var trueRange, falseRange Range
	switch expression.condition {
	case "":
		// if there is no condition, there is only one range of values
		// that can satisfy the condition
		{
			beforeRange := runReverseOperation(after, expression)
			beforeRanges = append(beforeRanges, beforeRange)
			return beforeRanges
		}
	case "<":
		// otherwise there could be two sets of values satisfying the conditions,
		// one where the instruction was applied and one where it wasn't
		// trueRange is just the range of all ints that satisfy the condition
		// falseRange is the range of ints that do not satisfy the condition
		{
			trueRange = Range{lo: math.MinInt, hi: expression.conditionalValue - 1}
			falseRange = Range{lo: expression.conditionalValue, hi: math.MaxInt}
		}
	default:
		{
			falseRange = Range{lo: math.MinInt, hi: expression.conditionalValue}
			trueRange = Range{lo: expression.conditionalValue + 1, hi: math.MaxInt}
		}
	}

	// for the ones where the instruction was applied, we find the valid range of values
	// where when you apply the operation it falls within the target
	beforeIfApplied := runReverseOperation(after, expression)
	ranIntersected, ranDidIntersect := intersect(trueRange, beforeIfApplied)
	if ranDidIntersect {
		beforeRanges = append(beforeRanges, ranIntersected)
	}

	// for the ones where the instruction was not applied, because they did not satisfy the
	// condition, the before values that would be conforming with the after values would have
	// to be simply the after values themselves
	skippedIntersected, skippedDidIntersect := intersect(falseRange, after)
	if skippedDidIntersect {
		beforeRanges = append(beforeRanges, skippedIntersected)
	}

	return beforeRanges
}

// merges ranges otherwise this would consume memory like crazy
func mergeRange(ranges []Range) []Range {
	if len(ranges) <= 1 {
		return ranges
	}
	slices.SortFunc(ranges, func(a, b Range) int {
		return cmp.Compare(a.lo, b.lo)
	})
	mergedRanges := make([]Range, 0)
	curr := ranges[0]
	for i := 1; i < len(ranges); i++ {
		if ranges[i].lo <= curr.hi+1 {
			curr.hi = max(ranges[i].hi, curr.hi)
			continue
		}
		mergedRanges = append(mergedRanges, curr)
		curr = ranges[i]
	}
	mergedRanges = append(mergedRanges, curr)
	return mergedRanges
}

func getValidRanges(expressions []Expression, target int) []Range {
	ranges := []Range{{lo: target, hi: target}}
	for i := range slices.Backward(expressions) {
		next := make([]Range, 0)
		for _, r := range ranges {
			next = append(next, getBeforeRanges(r, expressions[i])...)
		}
		ranges = next
		ranges = mergeRange(ranges)
	}
	return ranges
}

func solvePart2(pi int, lines []string) int {
	expressions := make([]Expression, 0)
	for _, line := range lines {
		expressions = append(expressions, getExpression(line))
	}
	ranges := getValidRanges(expressions, pi)
	count := 0
	for _, r := range ranges {
		count += r.hi - r.lo + 1
	}
	return count
}
