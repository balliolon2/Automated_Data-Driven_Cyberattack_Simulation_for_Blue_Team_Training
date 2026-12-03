import test from "node:test";
import assert from "node:assert/strict";
import {
  resolvePostTestEligibility,
  resolveStartPostTestErrorAction,
  resolveEvaluationCtaMode,
  shouldShowPreTestLevelUpCallout,
} from "../src/lib/postTestUnlock.ts";

test("resolvePostTestEligibility honors server-owned post_test_eligible and unlock reason", () => {
  const capUnlocked = resolvePostTestEligibility({
    all_domains_passed: false,
    completed_scenarios: 15,
    max_scenarios: 15,
    needs_training: false,
    post_test_eligible: true,
    post_test_unlock_reason: "max_scenarios_reached",
  });
  assert.deepEqual(capUnlocked, {
    eligible: true,
    unlockReason: "max_scenarios_reached",
    unlockedByCap: true,
    unlockedByMastery: false,
  });

  const masteryUnlocked = resolvePostTestEligibility({
    all_domains_passed: true,
    completed_scenarios: 15,
    max_scenarios: 15,
    needs_training: false,
    post_test_eligible: true,
    post_test_unlock_reason: "all_domains_passed",
  });
  assert.deepEqual(masteryUnlocked, {
    eligible: true,
    unlockReason: "all_domains_passed",
    unlockedByCap: false,
    unlockedByMastery: true,
  });

  const locked = resolvePostTestEligibility({
    all_domains_passed: false,
    completed_scenarios: 4,
    max_scenarios: 15,
    needs_training: true,
    post_test_eligible: false,
    post_test_unlock_reason: "",
  });
  assert.deepEqual(locked, {
    eligible: false,
    unlockReason: "",
    unlockedByCap: false,
    unlockedByMastery: false,
  });
});

test("resolvePostTestEligibility falls back cleanly when legacy status omits post_test_eligible", () => {
  const legacyCap = resolvePostTestEligibility({
    all_domains_passed: false,
    completed_scenarios: 15,
    max_scenarios: 15,
    needs_training: false,
  });
  assert.equal(legacyCap.eligible, true);
  assert.equal(legacyCap.unlockedByCap, true);
  assert.equal(legacyCap.unlockReason, "max_scenarios_reached");

  const legacyEarlyPass = resolvePostTestEligibility({
    all_domains_passed: true,
    completed_scenarios: 0,
    max_scenarios: 15,
    needs_training: true,
  });
  assert.equal(legacyEarlyPass.eligible, false);
  assert.equal(legacyEarlyPass.unlockReason, "");

  const omittedMax = resolvePostTestEligibility({
    all_domains_passed: false,
    completed_scenarios: 15,
    needs_training: true,
  });
  assert.equal(omittedMax.eligible, false);
  assert.equal(omittedMax.unlockedByCap, false);
  assert.equal(omittedMax.unlockReason, "");
});

test("resolveStartPostTestErrorAction distinguishes EXAM_SESSION_ACTIVE from unexpected failures", () => {
  assert.equal(
    resolveStartPostTestErrorAction({
      response: { status: 400, data: { code: "EXAM_SESSION_ACTIVE" } },
    }),
    "resume_active",
  );
  assert.equal(
    resolveStartPostTestErrorAction({
      response: { status: 403, data: { code: "EXAM_POSTTEST_LOCKED" } },
    }),
    "show_error",
  );
  assert.equal(resolveStartPostTestErrorAction(new Error("Network Error")), "show_error");
});

test("resolveEvaluationCtaMode avoids duplicate Start Post-Test CTA after completion", () => {
  assert.equal(resolveEvaluationCtaMode({ eligible: false, hasCompletedPostTest: false }), "training");
  assert.equal(resolveEvaluationCtaMode({ eligible: true, hasCompletedPostTest: false }), "start_post_test");
  assert.equal(resolveEvaluationCtaMode({ eligible: true, hasCompletedPostTest: true }), "view_summary");
});

test("shouldShowPreTestLevelUpCallout shows only on 5/5 passed Pre-Test with 0 completed scenarios", () => {
  const fivePassing = Array.from({ length: 5 }, () => ({ passed: true }));
  const oneFailing = [{ passed: true }, { passed: false }, { passed: true }, { passed: true }, { passed: true }];

  assert.equal(
    shouldShowPreTestLevelUpCallout({ examType: "pre", domains: fivePassing }),
    true,
  );
  assert.equal(
    shouldShowPreTestLevelUpCallout({ examType: "post", domains: fivePassing }),
    false,
  );
  assert.equal(
    shouldShowPreTestLevelUpCallout({ examType: "pre", domains: oneFailing }),
    false,
  );
  assert.equal(
    shouldShowPreTestLevelUpCallout({ domains: fivePassing, completedScenarios: 0 }),
    true,
  );
  assert.equal(
    shouldShowPreTestLevelUpCallout({ domains: fivePassing, completedScenarios: 1 }),
    false,
  );
  assert.equal(
    shouldShowPreTestLevelUpCallout({
      examType: "pre",
      domains: fivePassing,
      completedScenarios: 0,
      trainingLevel: "advanced",
    }),
    false,
  );
});
