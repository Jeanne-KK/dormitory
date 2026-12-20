import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { bahtToSatang, satangToBaht } from "./owner-api.ts";

describe("money conversion", () => {
  it("converts satang to baht", () => {
    assert.equal(satangToBaht(0), 0);
    assert.equal(satangToBaht(450000), 4500);
    assert.equal(satangToBaht(12345), 123.45);
  });

  it("converts baht to satang with rounding", () => {
    assert.equal(bahtToSatang(0), 0);
    assert.equal(bahtToSatang(4500), 450000);
    assert.equal(bahtToSatang(123.45), 12345);
    assert.equal(bahtToSatang(123.456), 12346);
  });

  it("round-trips whole baht values exactly", () => {
    for (const baht of [1, 20, 200, 3800, 4200, 4500, 9000, 123456]) {
      assert.equal(satangToBaht(bahtToSatang(baht)), baht);
    }
  });
});
