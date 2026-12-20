import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { daysBetween, parseMeterValue } from "./owner-utils.ts";

describe("parseMeterValue", () => {
  it("returns null for empty or whitespace-only input", () => {
    assert.equal(parseMeterValue(""), null);
    assert.equal(parseMeterValue("   "), null);
    assert.equal(parseMeterValue("\t\n"), null);
  });

  it("returns null for non-numeric input", () => {
    assert.equal(parseMeterValue("abc"), null);
    assert.equal(parseMeterValue("12px"), null);
    assert.equal(parseMeterValue("NaN"), null);
  });

  it("returns null for negative numbers and non-finite values", () => {
    assert.equal(parseMeterValue("-1"), null);
    assert.equal(parseMeterValue("-0.1"), null);
    assert.equal(parseMeterValue("Infinity"), null);
  });

  it("parses whole numbers and floors decimals", () => {
    assert.equal(parseMeterValue("0"), 0);
    assert.equal(parseMeterValue("109"), 109);
    assert.equal(parseMeterValue(" 12 "), 12);
    assert.equal(parseMeterValue("10.9"), 10);
  });
});

describe("daysBetween", () => {
  it("returns zero for the same day", () => {
    assert.equal(daysBetween("2026-11-15", "2026-11-15"), 0);
  });

  it("counts forward and backward days", () => {
    assert.equal(daysBetween("2026-11-15", "2026-12-15"), 30);
    assert.equal(daysBetween("2026-12-15", "2026-11-15"), -30);
  });

  it("handles month and year boundaries", () => {
    assert.equal(daysBetween("2026-01-31", "2026-02-01"), 1);
    assert.equal(daysBetween("2026-01-31", "2026-03-01"), 29);
    assert.equal(daysBetween("2026-12-31", "2027-01-01"), 1);
  });
});
