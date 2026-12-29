package engine_test

import (
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/engine"
)

type g4CovCase struct {
	name   string
	cid    string
	q      string
	exp    string
	ans    string
	want   string
	forbid string
}

func runG4CovCases(t *testing.T, eng *engine.Engine, cases []g4CovCase) {
	t.Helper()
	for _, tc := range cases {
		res := eng.GradeAnswerForQuestion(tc.cid, tc.q, tc.exp, tc.ans)
		if res.Correct {
			t.Fatalf("%s: expected wrong answer %q for %q (exp %q) to grade incorrect", tc.name, tc.ans, tc.q, tc.exp)
		}
		if !strings.Contains(res.Diagnosis, tc.want) {
			t.Fatalf("%s: diagnosis %q missing expected phrase %q", tc.name, res.Diagnosis, tc.want)
		}
		assertNoInferredIntent(t, tc.name, res.Diagnosis)
		if tc.forbid != "" && strings.Contains(res.Diagnosis, tc.forbid) {
			t.Fatalf("%s: diagnosis %q must not contain %q", tc.name, res.Diagnosis, tc.forbid)
		}
	}
}

func TestGrade4FeedbackCoverageFractions(t *testing.T) {
	eng, _ := newGrade4TestEngine(t, true)
	runG4CovCases(t, eng, []g4CovCase{
		{"frac_add_decomp_2_den", "frac.add.same", `Complete the decomposition: \(\frac{5}{8} = \frac{2}{8} + ?\)`, "3/8", "7/16", "Keep denominator 8 unchanged and find the missing part", ""},
		{"frac_add_decomp_3_sum", "frac.add.same", `Complete the decomposition: \(\frac{7}{8} = \frac{2}{8} + \frac{3}{8} + ?\)`, "2/8", "12/8", "Subtract the known parts from 7/8", ""},
		{"frac_add_decomp_3_den", "frac.add.same", `Complete the decomposition: \(\frac{7}{8} = \frac{2}{8} + \frac{3}{8} + ?\)`, "2/8", "2/16", "Keep denominator 8 unchanged and subtract the known parts", ""},
		{"frac_nl_left_of_1", "frac.basics.number_line", "A number line from 0 to 1 is split into 8 equal jumps. A point sits 2 jumps to the left of 1. What fraction is at the point?", "6/8", "2/8", "2/8 is 2 jumps to the right of 0", ""},
		{"frac_nl_flipped", "frac.basics.number_line", "A number line from 0 to 1 is split into 8 equal jumps. A point sits 3 jumps to the right of 0. What fraction is at the point?", "3/8", "8/3", "8/3 puts the total equal jumps on top", ""},
		{"frac_nl_off_by_1", "frac.basics.number_line", "A number line from 0 to 1 is split into 8 equal jumps. A point sits 3 jumps to the right of 0. What fraction is at the point?", "3/8", "4/8", "Check your jump count carefully", ""},
		{"frac_equiv_add_mult", "frac.basics.equivalent", `Find an equivalent fraction to \(\frac{2}{3}\) by multiplying numerator and denominator by 4.`, "8/12", "6/7", "Adding 4 to top and bottom gives 6/7", ""},
		{"frac_equiv_add_diff", "frac.basics.equivalent", `Write a fraction equivalent to \(\frac{2}{3}\) with denominator 12.`, "8/12", "11/12", "Adding 9 to top and bottom gives 11/12", ""},
		{"frac_equiv_stale_num", "frac.basics.equivalent", `Write a fraction equivalent to \(\frac{2}{3}\) with denominator 12.`, "8/12", "2/12", "The denominator scaled from 3 to 12", ""},
		{"frac_equiv_stale_den", "frac.basics.equivalent", `Write a fraction equivalent to \(\frac{2}{3}\) with denominator 12.`, "8/12", "8/3", "The numerator scaled to 8", ""},
		{"frac_cmp_100_eq_left", "frac.ops.compare", `Compare \(\frac{40}{100}\) and \(\frac{4}{10}\).`, "=", ">", "rewriting 4/10 in hundredths gives 40/100", ""},
		{"frac_cmp_100_neq_left", "frac.ops.compare", `Compare \(\frac{45}{100}\) and \(\frac{4}{10}\).`, ">", "<", "Rewrite 4/10 in hundredths: 4/10 = 40/100", ""},
		{"frac_cmp_100_eq_right", "frac.ops.compare", `Compare \(\frac{4}{10}\) and \(\frac{40}{100}\).`, "=", "<", "rewriting 4/10 in hundredths gives 40/100", ""},
		{"frac_cmp_100_neq_right", "frac.ops.compare", `Compare \(\frac{4}{10}\) and \(\frac{45}{100}\).`, "<", ">", "Rewrite 4/10 in hundredths: 4/10 = 40/100", ""},
		{"frac_cmp_eq_half", "frac.ops.compare", `Compare \(\frac{2}{4}\) and \(\frac{3}{6}\).`, "=", "<", "double each numerator in 2/4 and 3/6", ""},
		{"frac_cmp_eq_lcm", "frac.ops.compare", `Compare \(\frac{2}{3}\) and \(\frac{4}{6}\).`, "=", ">", "rewriting both with denominator 6", ""},
		{"frac_cmp_same_num", "frac.ops.compare", `Compare \(\frac{3}{4}\) and \(\frac{3}{8}\).`, ">", "<", "Both fractions take 3 pieces", ""},
		{"frac_cmp_same_den", "frac.ops.compare", `Compare \(\frac{3}{8}\) and \(\frac{5}{8}\).`, "<", ">", "Both fractions have the same denominator (8)", ""},
		{"frac_cmp_lt1_ge1", "frac.ops.compare", `Compare \(\frac{3}{4}\) and \(\frac{5}{3}\).`, "<", ">", "Compare against 1 whole: 3/4 is less than 1 whole", ""},
		{"frac_cmp_ge1_lt1", "frac.ops.compare", `Compare \(\frac{5}{3}\) and \(\frac{3}{4}\).`, ">", "<", "Compare against 1 whole: 5/3 is greater than 1 whole", ""},
		{"frac_cmp_100_other_den", "frac.ops.compare", `Compare \(\frac{3}{100}\) and \(\frac{1}{3}\).`, "<", ">", "Rewrite 3/100 and 1/3 with a common denominator", ""},
		{"frac_cmp_eq_straddle", "frac.ops.compare", `Compare \(\frac{1}{3}\) and \(\frac{3}{4}\).`, "<", "=", "compare both to 1/2", ""},
		{"frac_cmp_eq_no_straddle", "frac.ops.compare", `Compare \(\frac{2}{3}\) and \(\frac{3}{4}\).`, "<", "=", "rewrite both with denominator 12", ""},
		{"frac_cmp_def_straddle", "frac.ops.compare", `Compare \(\frac{1}{3}\) and \(\frac{3}{4}\).`, "<", ">", "Compare both fractions to 1/2 on the same whole", ""},
		{"frac_cmp_def_lcm", "frac.ops.compare", `Compare \(\frac{2}{3}\) and \(\frac{3}{4}\).`, "<", ">", "Rewrite 2/3 and 3/4 with denominator 12", ""},
		{"frac_mixed_sub_2d", "frac.mixed.sub", `Compute \(3 \frac{5}{8} - 1 \frac{2}{8}\).`, "2 3/8", "2 3/16", "Check the denominator: each piece is 1/8", ""},
		{"frac_mixed_sub_sum_improper", "frac.mixed.sub", `Compute \(3 \frac{1}{5} - 1 \frac{2}{5}\).`, "1 4/5", "23/5", "Check the minus sign: subtract 1 2/5 from 3 1/5", ""},
		{"frac_bench_fallback", "frac.ops.benchmark", "How many of these fractions are greater than 1/2: 1/4, 3/4, 2/3, 5/6?", "3", "2", "To test each fraction against 1/2, double the numerator", ""},
		{"frac_parts_den", "frac.basics.parts", `What is the denominator of \(\frac{3}{8}\)?`, "8", "3", "3 is the numerator (top number, counted parts)", ""},
	})
}

func TestGrade4FeedbackCoverageArithmeticOps(t *testing.T) {
	eng, _ := newGrade4TestEngine(t, true)
	runG4CovCases(t, eng, []g4CovCase{
		{"sub_single_add", "arith.sub.single", "What is 9 - 4?", "5", "13", "13 adds 9 and 4 together", ""},
		{"sub_single_off1", "arith.sub.single", "What is 9 - 4?", "5", "4", "Start at 9 and count back 4", ""},
		{"add4_trade_count", "arith.add.four_digit", "How many columns need a trade in 3,456 + 2,785?", "3", "2", "Check ones, tens and hundreds from right to left", ""},
		{"add4_est_pair", "arith.add.four_digit", "Round each number to the nearest hundred to estimate 3,420 + 2,580.", "6000", "5900", "Check the last two digits of 3,420 and 2,580 to round each number to the nearest hundred first", "3,400"},
		{"add4_est_generic", "arith.add.four_digit", "Estimate the sum of two four-digit numbers.", "6000", "5900", "Round each four-digit number to the nearest hundred first", ""},
		{"add4_ten_thousands", "arith.add.four_digit", "What is 6,111 + 5,111?", "11222", "1222", "Check the ten-thousands place: the thousands traded 1 ten-thousand", ""},
		{"add4_carry_missed_ge10", "arith.add.four_digit", "What is 2,156 + 1,146?", "3302", "3292", "the ones traded 1, so add 5 + 4 + 1 = 10", ""},
		{"add4_carry_missed_lt10", "arith.add.four_digit", "What is 2,126 + 1,136?", "3262", "3252", "the ones traded 1, so add 2 + 3 + 1 = 6", ""},
		{"add4_carry_other_ge10", "arith.add.four_digit", "What is 2,156 + 1,166?", "3322", "3382", "5 + 6 + 1 traded makes 12", ""},
		{"add4_carry_other_lt10", "arith.add.four_digit", "What is 2,126 + 1,136?", "3262", "3282", "including the traded 1 from the ones: 2 + 3 + 1 = 6", ""},
		{"add3_tens_carry", "arith.add.triple", "What is 128 + 236?", "364", "354", "Check the tens column including the traded ten", ""},
		{"add3_hundreds", "arith.add.triple", "What is 128 + 236?", "364", "264", "The tens and ones (64) match. Check the hundreds column", ""},
		{"mult3_zero_tens_4d", "arith.mult.triple", "What is 2,406 x 3?", "7218", "7208", "sends 1 ten into the 0 tens column", ""},
		{"mult3_lead_plus_rest", "arith.mult.triple", "What is 325 x 4?", "1300", "1225", "4 multiplies the remaining 25 as well", ""},
		{"div_long_mult", "arith.div.long", "What is 240 ÷ 6?", "40", "1440", "divides 240 by 6 instead of multiplying", ""},
		{"div_long_sub", "arith.div.long", "What is 240 ÷ 6?", "40", "234", "divide 240 by 6 instead of subtracting", ""},
		{"div_long_lead_only", "arith.div.long", "What is 456 ÷ 4?", "114", "100", "100 accounts only for the hundreds chunk", ""},
		{"div_interp_full_only", "arith.div.interpret_remainder", "There are 29 marbles packed 4 per bag. How many completely full bags can be made?", "7", "8", "asks only for completely full groups of 4", ""},
		{"sub0_add_missing", "arith.sub.zeros", "400 minus a number equals 165. What is the number?", "235", "565", "565 is the sum 400 + 165. Subtract the known part from 400", ""},
		{"sub0_add_word", "arith.sub.zeros", "A club has a goal of 400 dollars and has raised 165 dollars. How much more do they need?", "235", "565", "565 is the sum 400 + 165. Find how much more brings the amount raised to the goal", ""},
		{"sub0_add_direct", "arith.sub.zeros", "What is 400 - 165?", "235", "565", "565 is the sum 400 + 165. The question asks for 400 minus 165", ""},
		{"sub0_flip_ones", "arith.sub.zeros", "What is 400 - 165?", "235", "365", "Can 0 ones cover 5?", ""},
		{"sub0_flip_tens", "arith.sub.zeros", "What is 408 - 165?", "243", "363", "Can 0 tens cover 6?", ""},
		{"sub0_flip_hundreds", "arith.sub.zeros", "What is 4,088 - 1,625?", "2463", "3663", "Check each column from the right. If you reversed the digits", ""},
		{"sub0_plus1000", "arith.sub.zeros", "What is 4,000 - 1,234?", "2766", "3766", "1,000 too high", ""},
		{"sub0_plus100", "arith.sub.zeros", "What is 400 - 165?", "235", "335", "100 too high", ""},
		{"sub0_mid_zero_10", "arith.sub.zeros", "What is 400 - 165?", "235", "245", "Watch the middle zero", ""},
	})
}

func TestGrade4FeedbackCoveragePlaceRoundMoney(t *testing.T) {
	eng, _ := newGrade4TestEngine(t, true)
	runG4CovCases(t, eng, []g4CovCase{
		{"place_millions_exp", "arith.place.millions", "In 4,325,000, How many whole millions are shown?", "4", "4000000", "not the expanded value", "count 4"},
		{"place_thousands_exp", "arith.place.millions", "In 4,325,000, how many thousands are shown in the thousands period?", "325", "325000", "middle period", "count 325"},
		{"place_thousands_other", "arith.place.millions", "In 4,325,000, how many thousands are shown in the thousands period?", "325", "4", "Read the three-digit group in the middle thousands period", ""},
		{"place_digit_val", "arith.place.thousands", "In the number 45,678, what is the value of the digit 5?", "5000", "5", "5 is the digit itself", ""},
		{"place_named_val", "arith.place.thousands", "In the number 45,678, what is the value of the digit in the thousands place?", "5000", "5", "5 is the digit in the thousands place", ""},
		{"place_tens_digit", "arith.place.tens", "In the number 47, what is the value of the digit 4?", "40", "4", "4 is the digit itself", ""},
		{"place_tens_ones", "arith.place.tens", "In the number 47, what is the value of the digit 7?", "7", "70", "7 sits in the ones place", ""},
		{"est_sum_sub_trap", "arith.estimate.sum", "Round each number to the nearest hundred to estimate 480 + 210.", "700", "300", "subtracts the rounded hundreds", ""},
		{"missing_addend_sum", "arith.add.missing_addend", "What number added to 38 makes 65?", "27", "103", "103 adds 38 and 65 together", ""},
		{"make_ten_first_jump", "arith.ops.making_ten", "To add 27 + 8 by making a ten, what is the leftover part of 8?", "5", "3", "3 is the first jump that reaches 30", ""},
		{"make_ten_full_sum", "arith.ops.making_ten", "To add 27 + 8 by making a ten, what is the leftover part of 8?", "5", "35", "35 is the full sum", ""},
		{"sub_double_add", "arith.sub.double", "What is 54 - 21?", "33", "75", "75 is the sum 54 + 21", ""},
		{"sub_double_drop0", "arith.sub.double", "What is 54 - 24?", "30", "3", "The ones match (4 - 4 = 0)", ""},
		{"order_sub_right", "arith.order_ops.basic", "Evaluate: 20 - 3 x 4", "8", "68", "68 subtracted 20 - 3 first", ""},
		{"order_mul_add_left", "arith.order_ops.basic", "Evaluate: 3 x 4 + 5", "17", "27", "27 added 4 + 5 before multiplying", ""},
		{"order_mul_sub_left", "arith.order_ops.basic", "Evaluate: 3 x 9 - 4", "23", "15", "15 subtracted 9 - 4 before multiplying", ""},
		{"time_hour_change", "arith.time.elapsed", "How many minutes are from 2:45 p.m. to 3:10 p.m.?", "25", "35", "Notice the hour changed from 2 to 3", ""},
		{"mult_double_tens_zero", "arith.mult.double", "What is 40 x 3?", "120", "70", "40 is 4 tens, so multiply 4 x 3 = 12 tens", ""},
		{"money_add_price_bill", "arith.money.change", "An item costs $2.35 and you pay with a $5.00 bill. How many cents in change?", "265", "735", "735 adds the price and the bill together", ""},
		{"money_next_dollar", "arith.money.change", "An item costs $2.35 and you pay with a $5.00 bill. How many cents in change?", "265", "65", "65 cents reaches only the next dollar", ""},
		{"money_off_by_10", "arith.money.change", "An item costs $2.35 and you pay with a $5.00 bill. How many cents in change?", "265", "275", "Check the cents needed to make 100", ""},
		{"round_drop_10k", "arith.round.thousands", "Round 42,600 to the nearest 1,000.", "43000", "3000", "Keep the ten-thousands digit", ""},
		{"round_100_not_1000", "arith.round.thousands", "Round 42,640 to the nearest 1,000.", "43000", "42600", "42,600 rounds to the nearest hundred", ""},
		{"round_1000_not_100", "arith.round.thousands", "Round 42,640 to the nearest 100.", "42600", "43000", "43,000 rounds to the nearest 1,000 instead of the nearest 100", ""},
	})
}

func TestGrade4FeedbackCoverageWordAndMultiStep(t *testing.T) {
	eng, _ := newGrade4TestEngine(t, true)
	eqQ := "A baker packs 4 trays of 6 rolls and gets 5 more. Which equation finds n?\n\nA) 4 x 6 + 5 = n\nB) 4 x 5 + 6 = n\nC) (4 + 6) x 5 = n\nD) 4 x 6 - 5 = n"
	runG4CovCases(t, eng, []g4CovCase{
		{"cmp_altogether_sum", "arith.word.comparison", "Maya has 6 shells. Leo has 4 times as many shells. How many shells do they have altogether?", "30", "10", "10 is 6 + 4", ""},
		{"cmp_how_many_times_diff", "arith.word.comparison", "A rope is 24 meters long and a ribbon is 6 meters long. How many times as long is the rope?", "4", "18", "18 is the difference 24 - 6", ""},
		{"cmp_that_is_times_diff", "arith.word.comparison", "Maya has 24 shells. That is 4 times as many as Leo. How many shells does Leo have?", "6", "20", "20 is the difference 24 - 4", ""},
		{"cmp_that_is_more_add", "arith.word.comparison", "Maya has 24 shells. That is 6 more shells than Leo. How many shells does Leo have?", "18", "30", "Check which item is smaller", ""},
		{"cmp_more_mult", "arith.word.comparison", "Maya has 8 shells. Leo has 3 more shells than Maya. How many shells does Leo have?", "11", "24", "24 is 8 x 3", ""},
		{"ms_harbor_sum_all", "arith.word.multi_step", "A harbor store sells 3 packs of 4 coils and 2 boxes of 5 coils. How many coils in all?", "22", "14", "Each pack and each box holds equal groups", ""},
		{"ms_harbor_fallback", "arith.word.multi_step", "A harbor store sells 3 packs of 4 coils and 2 boxes of 5 coils. How many coils in all?", "22", "99", "Use three steps: multiply packs by coils per pack", ""},
		{"ms_packs_remain_s1", "arith.word.multi_step", "A baker packs 4 trays of 6 rolls and sells 5 rolls. How many rolls remain?", "19", "24", "That finishes Step 1 (total packed), not the final question", ""},
		{"ms_packs_in_all_s1", "arith.word.multi_step", "A baker packs 4 trays of 6 rolls and receives 5 more rolls. How many rolls are there in all?", "29", "24", "now add the extra items received", ""},
		{"ms_lantern_kit_1", "arith.word.multi_step", "Each lantern kit needs 3 top panes and 4 side panes. How many panes for 5 kits?", "35", "7", "number of panes for 1 kit", ""},
		{"ms_lantern_kit_one_part", "arith.word.multi_step", "Each lantern kit needs 3 top panes and 4 side panes. How many panes for 5 kits?", "35", "23", "Every kit needs BOTH top panes and side panes", ""},
		{"ms_fish_step1", "arith.word.multi_step", "A boat catches 14 fish in the morning and 10 fish in the afternoon. Each crate holds 6 fish. How many crates are needed to pack all of the fish?", "4", "24", "Step 1 total number of fish", ""},
		{"ms_fish_even_extra", "arith.word.multi_step", "A boat catches 14 fish in the morning and 10 fish in the afternoon. Each crate holds 6 fish. How many crates are needed to pack all of the fish?", "4", "5", "24 divides evenly by 6 with 0 left over", ""},
		{"ms_sets_aside_s1", "arith.word.multi_step", "A baker makes 30 rolls, sets aside 6 rolls for display and packs the rest into 4 baskets. How many rolls per basket?", "6", "24", "rolls left to pack", ""},
		{"ms_sets_aside_skip", "arith.word.multi_step", "A baker makes 32 rolls, sets aside 8 rolls for display and packs the rest into 4 baskets. How many rolls per basket?", "6", "8", "subtract the rolls set aside", ""},
		{"ms_markers_s1", "arith.word.multi_step", "A teacher has 4 packs of 6 markers and shares all the markers equally among 3 tables. How many markers per table?", "8", "24", "Step 1 (total markers)", ""},
		{"ms_budget_left_add", "arith.word.multi_step", "A club has a 100 dollar budget and buys 2 helmets at 15 dollars and 3 vests at 10 dollars. How many dollars are left in the budget?", "40", "160", "Check reasonableness: buying gear spends money", ""},
		{"ms_budget_left_one", "arith.word.multi_step", "A club has a 100 dollar budget and buys 2 helmets at 15 dollars and 3 vests at 10 dollars. How many dollars are left in the budget?", "40", "70", "subtract BOTH purchases (helmets and vests)", ""},
		{"ms_budget_spend_one", "arith.word.multi_step", "A club has a 100 dollar budget and buys 2 helmets at 15 dollars and 3 vests at 10 dollars. How many dollars does the club spend altogether?", "60", "30", "add BOTH purchases (helmets and vests)", ""},
		{"ms_refund_only", "arith.word.multi_step", "A club has a 50 dollar budget, gets a refund for 2 returned items of 15 dollars each and splits the money to spend on each vest across 4 vests. How much per vest?", "20", "30", "only the refund amount", ""},
		{"ms_vest_helmets_only", "arith.word.multi_step", "A club has a 100 dollar budget, buys 3 helmets at 10 dollars each and splits the rest to spend on each vest across 5 vests. How much per vest?", "14", "30", "only the cost of the helmets", ""},
		{"ms_rope_cut_only", "arith.word.multi_step", "A crew starts with 50 meters of rope, cuts 3 pieces of 4 meters each and splits the rest into 2 equal pieces. How many meters long is each remaining piece?", "19", "12", "only the length cut off in Step 1", ""},
		{"ms_rope_join_only", "arith.word.multi_step", "A crew starts with 20 meters of rope, joins 3 pieces of 4 meters each and splits all of it into 4 equal pieces. How many meters long is each piece?", "8", "12", "only the added rope length", ""},
		{"ms_rope_left_one", "arith.word.multi_step", "A crew starts with 80 meters of rope, cuts 3 pieces of 5 meters and 2 pieces of 7 meters. How many meters of rope are left?", "51", "65", "subtract BOTH sets of cut pieces", ""},
		{"ms_rope_cut_one", "arith.word.multi_step", "A crew starts with 80 meters of rope, cuts 3 pieces of 5 meters and 2 pieces of 7 meters. How many meters of rope does the crew cut altogether?", "29", "15", "add BOTH sets of cut pieces", ""},
		{"ms_eq_empty_choice", "arith.word.multi_step", eqQ, "4 x 6 + 5 = n", "", "Match each step of the story in order", ""},
		{"ms_eq_same_op", "arith.word.multi_step", eqQ, "4 x 6 + 5 = n", "B", "Match each number and operation to what happens in the story", ""},
	})
}

func TestGrade4FeedbackCoveragePatternsMeasureData(t *testing.T) {
	eng, _ := newGrade4TestEngine(t, true)
	runG4CovCases(t, eng, []g4CovCase{
		{"pat_ones_ge10", "prealg.func.rule", "Start at 3 and use the rule 'add 5'. What is the ones digit of the 10th number?", "8", "48", "ones digit only", ""},
		{"pat_ones_add10", "prealg.func.rule", "Start at 3 and use the rule 'add 10'. What is the ones digit of the 10th number?", "3", "5", "Adding 10 adds 0 to the ones place", ""},
		{"pat_add_off1", "prealg.func.rule", "Start at 4 and follow the rule 'add 3': 4, 7, 10, ... What is the 6th number?", "19", "16", "Count the positions carefully", ""},
		{"pat_sub_4th", "prealg.func.rule", "Start at 40 and follow the rule 'subtract 3': 40, 37, 34, ... What is the 6th number?", "25", "31", "4th number in the pattern", ""},
		{"pat_sub_off1", "prealg.func.rule", "Start at 40 and follow the rule 'subtract 3': 40, 37, 34, ... What is the 6th number?", "25", "28", "Count the positions carefully", ""},
		{"pat_mul_4th", "prealg.func.rule", "Start at 2 and follow the rule 'multiply by 3': 2, 6, 18, ... What is the 5th number?", "162", "54", "4th number in the pattern", ""},
		{"pat_stars_no_base", "prealg.func.rule", "A banner has 2 permanent corner stars plus 3 stars per panel: Figure 1 has 5, Figure 2 has 8, Figure 3 has 11. How many stars in Figure 6?", "20", "18", "Remember the 2 permanent corner stars", ""},
		{"pat_stars_fig4", "prealg.func.rule", "A banner has 2 permanent corner stars plus 3 stars per panel: Figure 1 has 5, Figure 2 has 8, Figure 3 has 11. How many stars in Figure 6?", "20", "14", "That is Figure 4", ""},
		{"pat_square_linear", "prealg.func.rule", "Each figure is a grid of 1-by-1 square tiles: Figure 1 has 1, Figure 2 has 4, Figure 3 has 9. How many tiles in Figure 5?", "25", "19", "Square figures grow by larger jumps", ""},
		{"dec_add_100_to_10_mul", "arith.dec.add", "Write 40/100 as an equivalent fraction with denominator 10.", "4/10", "400/10", "divides by 10 rather than multiplying by 10", ""},
		{"dec_add_scale_wrong", "arith.dec.add", "Add 3/10 + 4/100.", "34/100", "43/100", "Only the tenths fraction (3/10) scales by 10", ""},
		{"meas_conv_add", "prealg.measure.convert", "Convert 5 kilograms to grams.", "5000", "1005", "by multiplying (5 x 1000), not adding", ""},
		{"meas_conv_time100", "prealg.measure.convert", "Convert 4 minutes to seconds.", "240", "400", "Time uses groups of 60, not 100", ""},
		{"meas_conv_1000_vs_100", "prealg.measure.convert", "Convert 5 kilograms to grams.", "5000", "500", "1,000 (not 100) smaller units", ""},
		{"meas_conv_fallback", "prealg.measure.convert", "Convert 5 yards to feet.", "15", "9", "Each 1 larger unit holds 3 smaller units", ""},
		{"meas_mix_no_extra", "prealg.measure.convert", "Convert 3 meters 25 centimeters to centimeters.", "325", "300", "converts the larger unit only", ""},
		{"meas_mix_1000_vs_100", "prealg.measure.convert", "Convert 4 kilograms 250 grams to grams.", "4250", "650", "1,000 (not 100) smaller units", ""},
		{"meas_mix_100_vs_10", "prealg.measure.convert", "Convert 4 meters 25 centimeters to centimeters.", "425", "65", "100 centimeters (not 10)", ""},
		{"meas_word_altogether", "prealg.measure.convert", "The first rope is 2 meters 30 centimeters and the second is 100 centimeters. How many centimeters altogether?", "330", "130", "combined total altogether", ""},
		{"meas_word_diff", "prealg.measure.convert", "The first rope is 2 meters 30 centimeters and the second is 100 centimeters. How many centimeters longer is the larger than the smaller?", "130", "330", "how much larger one amount is than the other", ""},
		{"meas_tbl_1000", "prealg.measure.convert", "Complete this conversion table (kilograms to grams): | 1 kg = 1,000 g | 4 kg = ? g", "4000", "400", "each larger unit equals 1,000 smaller units, not 100", ""},
		{"meas_tbl_100", "prealg.measure.convert", "Complete this conversion table (meters to centimeters): | 1 m = 100 cm | 4 m = ? cm", "400", "40", "each larger unit equals 100 smaller units, not 10", ""},
		{"meas_tbl_fallback", "prealg.measure.convert", "Complete this conversion table for yards and feet.", "12", "9", "Use the table rule: multiply by 3", ""},
		{"lp_bar_graph", "stat.data.line_plot", "Scaled bar graph (each step = 5): how many more apples than pears?", "15", "10", "Check the bar graph scale first", ""},
		{"lp_combined_ends", "stat.data.line_plot", "Line plot of lengths: what is the combined length of the longest and shortest ribbons?", "5/4", "3/4", "add the shortest and longest", ""},
		{"lp_diff_groups", "stat.data.line_plot", "Line plot of lengths: what is the difference between the total length of group A and group B?", "1/2", "3/2", "difference between the two groups", ""},
		{"lp_combined_groups", "stat.data.line_plot", "Line plot of lengths: what is the combined total length of both groups?", "3/2", "1/2", "combined total length", ""},
	})
}

func TestGrade4FeedbackCoverageGeometryAndDecimals(t *testing.T) {
	eng, _ := newGrade4TestEngine(t, true)
	widerQ := "An angle of 40 degrees opens 15 degrees wider.\n\nA) Opens to 55 degrees\nB) Drops to 25 degrees\nC) Stays at 40 degrees\nD) Turns to 15 degrees"
	closerQ := "An angle of 40 degrees moves 15 degrees closer.\n\nA) Drops to 25 degrees\nB) Opens to 55 degrees\nC) Stays at 40 degrees\nD) Turns to 15 degrees"
	runG4CovCases(t, eng, []g4CovCase{
		{"ang_meas_tag_sum", "geo.basic.angle_measure", "Measure this angle [protractor:30,110].", "80", "140", "140 degrees is the sum of both scale marks", ""},
		{"ang_meas_text_sum", "geo.basic.angle_measure", "One ray points to 30 degrees and the other ray points to 110 degrees. What is the angle measure?", "80", "140", "140 degrees is the sum of both scale marks", ""},
		{"perim_two_widths", "geo.quad.perimeter", "A rectangle has a perimeter of 30 meters and a length of 9 meters. What is its width?", "6", "12", "12 m is the combined length of both widths", ""},
		{"perim_square_area", "geo.quad.perimeter", "A square has a side length of 6 meters. What is its perimeter?", "24", "36", "36 matches 6 x 6, which is the square's area", ""},
		{"area_rect_sum", "geo.quad.area", "A rectangle is 7 meters long and 4 meters wide. What is its area?", "28", "11", "11 is the sum of one length and one width", ""},
		{"area_lshape_box", "geo.quad.area", "An L-shaped room has a top width of 4 feet, a left height of 8 feet, a bottom width of 9 feet and a right height of 3 feet. What is its area?", "47", "72", "multiplies the full outer box (9 x 8 = 72)", ""},
		{"area_lshape_perim", "geo.quad.area", "An L-shaped room has a top width of 4 feet, a left height of 8 feet, a bottom width of 9 feet and a right height of 3 feet. What is its area?", "47", "24", "Adding edge lengths finds distance around the outside", ""},
		{"area_same_perim", "geo.quad.area", "Two rectangular gardens both have a perimeter of 24 feet. Garden A is 6 feet by 6 feet and Garden B is 8 feet by 4 feet. How many square feet greater is the larger area?", "4", "8", "Find each garden's area separately", ""},
		{"area_same_area", "geo.quad.area", "Two rectangular patios both have an area of 24 square feet. Patio A is 6 feet by 4 feet and Patio B is 8 feet by 3 feet. How many feet greater is the larger perimeter?", "2", "4", "Find each patio's perimeter separately", ""},
		// Defensive fallback-branch probes (exercise regex-miss guards when a prompt lacks a fraction or explicit degree count).
		{"ang_360_defensive_fallback", "geo.basic.angles", "An angle turns through part of a full 360-degree circle. How many degrees is it?", "90", "45", "Split 360 into equal parts by the denominator", ""},
		{"ang_1deg_defensive_fallback", "geo.basic.angles", "An angle is made of several one-degree angles. Which fraction of a circle is it?", "1/4", "1/6", "Each one-degree angle is 1/360", ""},
		{"ang_wider", "geo.basic.angles", widerQ, "Opens to 55 degrees", "B", "Turning one ray wider increases the opening", ""},
		{"ang_closer", "geo.basic.angles", closerQ, "Drops to 25 degrees", "B", "Turning one arm closer decreases the opening", ""},
		{"dec_intro_04_vs_004", "arith.dec.intro", "Write 4/10 as a decimal.", "0.4", "0.04", "0.04 has 4 hundredths, not 4 tenths", ""},
		{"dec_intro_mixed_10_100", "arith.dec.intro", "Write 2.6 as a mixed number.", "2 6/10", "2 6/100", "2.6 has 6 in the tenths place", ""},
		{"dec_nl_starts_at_whole", "arith.dec.intro", "A number line from 2 to 3 is split into 10 equal tenths. Which decimal sits at tick 4 past 2?", "2.4", "0.4", "This number line starts at 2, not 0", ""},
		{"dec_nl_keep_whole", "arith.dec.intro", "Write 2 37/100 as a decimal.", "2.37", "0.37", "Keep the whole number 2 before the decimal point", ""},
		{"dec_nl_less_than_1", "arith.dec.intro", "Write 37/100 as a decimal.", "0.37", "1.37", "This fraction is less than 1 whole", ""},
	})
}

func runG4FormCases(t *testing.T, eng *engine.Engine, cases []g4CovCase) {
	t.Helper()
	for _, tc := range cases {
		res := eng.GradeAnswerForQuestion(tc.cid, tc.q, tc.exp, tc.ans)
		if res.Correct {
			t.Fatalf("%s: expected form rejection for %q (exp %q) to grade incorrect", tc.name, tc.ans, tc.exp)
		}
		if !strings.Contains(res.Feedback, tc.want) {
			t.Fatalf("%s: feedback %q missing expected phrase %q", tc.name, res.Feedback, tc.want)
		}
		assertNoInferredIntent(t, tc.name, res.Feedback)
	}
}

// TestGrade4FormFeedbackCoverageMixedAndData exercises the form-grading
// Feedback: branches in grade4GradeAnswer for division remainders, mixed
// number operations and line plots independently of grade4Diagnose cues.
func TestGrade4FormFeedbackCoverageMixedAndData(t *testing.T) {
	eng, _ := newGrade4TestEngine(t, true)
	qMixAdd := `Compute \(2 \frac{1}{5} + 1 \frac{2}{5}\).`
	qMixSub := `Compute \(3 \frac{1}{5} - 2 \frac{3}{5}\).`
	qPlotLen := "Line plot of ribbon lengths in inches (1 1/2, 1 3/4, 1 3/4): what is the combined length of the two longest ribbons?"
	runG4FormCases(t, eng, []g4CovCase{
		{"form_div_wrong_int", "arith.div.long", "Divide 512 by 6.", "85 R 2", "80", "Write both the quotient and the remainder using the letter R.", ""},
		{"form_div_bad_sep", "arith.div.long", "Divide 512 by 6.", "85 R 2", "85 rem 2", "Write the quotient, the letter R and the remainder.", ""},
		{"form_mix_zero_num_wrong", "frac.mixed.add", qMixAdd, "3 3/5", "2 0/5", "Check the whole number and fraction parts.", ""},
		{"form_mix_zero_whole_wrong", "frac.mixed.add", qMixAdd, "3 3/5", "0 2/5", "Check the whole number and fraction parts.", ""},
		{"form_mix_multi_whole_trade", "frac.mixed.add", `Compute \(2 \frac{3}{5} + 1 \frac{3}{5}\).`, "4 1/5", "2 11/5", "11/5 is at least 2 wholes", ""},
		{"form_mix_int_equiv_frac", "frac.mixed.add", `Compute \(2 \frac{2}{5} + 1 \frac{3}{5}\).`, "4", "20/5", "That equals 4, yet write it as the whole number 4.", ""},
		{"form_mix_int_wrong_frac", "frac.mixed.add", `Compute \(2 \frac{2}{5} + 1 \frac{3}{5}\).`, "4", "19/5", "Check the whole number and fraction parts.", ""},
		{"form_mix_proper_wrong_frac", "frac.mixed.sub", qMixSub, "3/5", "2/5", "Check the numerator and denominator.", ""},
		{"form_mix_proper_decimal", "frac.mixed.sub", qMixSub, "3/5", "0.6", "Write your answer as a proper fraction, not a decimal.", ""},
		{"form_mix_proper_nonfrac", "frac.mixed.sub", qMixSub, "3/5", "2", "Check the whole number and fraction parts.", ""},
		{"form_mix_mixed_nonmatch", "frac.mixed.add", qMixAdd, "3 3/5", "3", "Check the whole number and fraction parts.", ""},
		{"form_plot_unparseable", "stat.data.line_plot", "Make a line plot (by 1/4): 1/4, 1/2, 1/2", "1/4:1, 1/2:2", "not a plot", "Place X-marks on the line plot for every measurement in the list.", ""},
		{"form_plot_unregrouped_wrong", "stat.data.line_plot", qPlotLen, "3 1/2", "2 5/2", "Check the whole number and fraction parts.", ""},
		{"form_plot_mixed_wrong", "stat.data.line_plot", qPlotLen, "3 1/2", "2 1/2", "Check the whole number and fraction parts.", ""},
	})
}

// TestGrade4FormFeedbackCoverageFractionsAndDecimals exercises the remaining
// form-grading Feedback: branches in grade4GradeAnswer for like-denominator
// fractions, mixed conversions, decimals, expanded form and number lines.
func TestGrade4FormFeedbackCoverageFractionsAndDecimals(t *testing.T) {
	eng, _ := newGrade4TestEngine(t, true)
	runG4FormCases(t, eng, []g4CovCase{
		{"form_frac_unregrouped_match", "frac.add.same", `Add \(\frac{3}{4} + \frac{2}{4}\).`, "5/4", "0 5/4", "Write the result cleanly as a whole number, simple fraction or proper mixed number.", ""},
		{"form_frac_unregrouped_wrong", "frac.add.same", `Add \(\frac{3}{4} + \frac{2}{4}\).`, "5/4", "1 5/4", "Check the numerator and denominator.", ""},
		{"form_frac_mixed_wrong", "frac.add.same", `Add \(\frac{3}{4} + \frac{2}{4}\).`, "5/4", "2 1/4", "Check the numerator and denominator.", ""},
		{"form_conv_mixed_wrong", "frac.mixed.convert", `Convert \(\frac{8}{7}\) to a mixed number.`, "1 1/7", "2 1/7", "Check the whole number and leftover fraction parts.", ""},
		{"form_conv_mixed_wrong_imp", "frac.mixed.convert", `Convert \(\frac{8}{7}\) to a mixed number.`, "1 1/7", "9/7", "Divide the top by the bottom to write the whole number and the leftover fraction.", ""},
		{"form_conv_imp_wrong_frac", "frac.mixed.convert", `Convert \(2 \frac{3}{4}\) to an improper fraction.`, "11/4", "9/4", "Multiply the whole number by the denominator and add the numerator.", ""},
		{"form_conv_imp_nonfrac", "frac.mixed.convert", `Convert \(2 \frac{3}{4}\) to an improper fraction.`, "11/4", "not a fraction", "Multiply the whole number by the denominator and add the numerator.", ""},
		{"form_dec_mixed_nonmatch", "arith.dec.intro", "Write 2.6 as a mixed number.", "2 6/10", "2.5", "Keep the whole number and write the tenths or hundredths as a fraction.", ""},
		{"form_dec_frac_nonmatch", "arith.dec.intro", "Write 0.6 as a fraction.", "6/10", "0.5", "Write the decimal as a fraction over 10 or 100.", ""},
		{"form_dec_expr_rejected", "arith.dec.intro", "Write 2 3/10 as a decimal.", "2.3", "2 + 0.3", "Write one single decimal number.", ""},
		{"form_dec_nonnum_rejected", "arith.dec.intro", "Write 2 3/10 as a decimal.", "2.3", "two point three", "Write your answer as a decimal number.", ""},
		{"form_dec_add_unregrouped", "arith.dec.add", "Add 4/10 + 75/100.", "115/100", "0 115/100", "Write the sum as a clean fraction over 100 or a proper mixed number.", ""},
		{"form_exp_skip_zero", "arith.place.expanded", "Write the nonzero place values of 4,305.", "4000,300,5", "4000, 300, 0, 5", "Skip zero digits when writing nonzero place values.", ""},
		{"form_nl_nonfrac_wrong", "frac.basics.number_line", "A number line from 0 to 1 is split into 4 equal jumps. A point sits 3 jumps to the right of 0. What fraction is at the point?", "3/4", "0.5", "Write the point's location as a fraction (like 3/4).", ""},
	})
}
