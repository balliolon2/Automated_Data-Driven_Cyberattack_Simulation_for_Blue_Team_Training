import test from "node:test";
import assert from "node:assert/strict";
import {
  buildAdminLearnersExportUrl,
  buildAdminLearnersQueryParams,
  extractDownloadFilename,
  formatElapsedDuration,
  formatLearningGain,
  formatScorePct,
  isScenarioRangeValid,
} from "../src/lib/adminLearners.ts";

test("distinguishes null from 0 in score and gain formatting", () => {
  assert.equal(formatScorePct(null), "—");
  assert.equal(formatScorePct(undefined), "—");
  assert.equal(formatScorePct(0), "0.0%");
  assert.equal(formatScorePct(83.33), "83.3%");

  assert.equal(formatLearningGain(null), "—");
  assert.equal(formatLearningGain(0), "0.0%");
  assert.equal(formatLearningGain(26.66), "+26.7%");
  assert.equal(formatLearningGain(-5.25), "-5.3%");
});

test("formats elapsed simulation seconds cleanly", () => {
  assert.equal(formatElapsedDuration(0), "0m 0s");
  assert.equal(formatElapsedDuration(95), "1m 35s");
  assert.equal(formatElapsedDuration(3665), "1h 1m");
});

test("validates min/max scenario bounds", () => {
  assert.equal(isScenarioRangeValid("", ""), true);
  assert.equal(isScenarioRangeValid("5", "10"), true);
  assert.equal(isScenarioRangeValid("10", "10"), true);
  assert.equal(isScenarioRangeValid("12", "5"), false);
});

test("builds URLSearchParams omitting default sort and page", () => {
  const params = buildAdminLearnersQueryParams({
    search: "alice",
    level: "advanced",
    stage: "post_test_done",
    minScenarios: "5",
    maxScenarios: "15",
    sortBy: "learning_gain",
    sortDir: "asc",
    page: 2,
    pageSize: 20,
  });
  assert.equal(params.get("search"), "alice");
  assert.equal(params.get("level"), "advanced");
  assert.equal(params.get("stage"), "post_test_done");
  assert.equal(params.get("min_scenarios"), "5");
  assert.equal(params.get("max_scenarios"), "15");
  assert.equal(params.get("sort_by"), "learning_gain");
  assert.equal(params.get("sort_dir"), "asc");
  assert.equal(params.get("page"), "2");
  assert.equal(params.has("page_size"), false);
});

test("builds export URL without pagination and extracts Content-Disposition filename", () => {
  const url = buildAdminLearnersExportUrl(
    {
      search: "alice",
      level: "advanced",
      stage: "",
      minScenarios: "5",
      maxScenarios: "10",
      sortBy: "learning_gain",
      sortDir: "desc",
      page: 3,
      pageSize: 50,
    },
    "csv",
  );
  assert.equal(
    url,
    "/api/admin/learners/export?search=alice&level=advanced&min_scenarios=5&max_scenarios=10&sort_by=learning_gain&format=csv",
  );
  assert.equal(
    extractDownloadFilename('attachment; filename="learner_progress_20261202.csv"', "fallback.csv"),
    "learner_progress_20261202.csv",
  );
  assert.equal(extractDownloadFilename(undefined, "fallback.csv"), "fallback.csv");
});
