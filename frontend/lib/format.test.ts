import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { addDays, formatBaht, formatThaiDate, formatThaiDateTime, toInputDate } from "./format.ts";

describe("formatThaiDate", () => {
  it("formats a calendar date with a Buddhist year", () => {
    assert.equal(formatThaiDate("2026-12-05"), "5 ธันวาคม 2569");
    assert.equal(formatThaiDate("2026-06-01"), "1 มิถุนายน 2569");
    assert.equal(formatThaiDate("2027-05-31"), "31 พฤษภาคม 2570");
  });

  it("formats a datetime string as a date in the Buddhist calendar", () => {
    assert.equal(formatThaiDate("2026-11-03T09:40:00"), "3 พฤศจิกายน 2569");
  });
});

describe("formatThaiDateTime", () => {
  it("formats date and time with a Buddhist year", () => {
    assert.equal(formatThaiDateTime("2026-11-03T09:40:00"), "3 พ.ย. 2569 09:40");
    assert.equal(formatThaiDateTime("2026-10-04T14:15:00"), "4 ต.ค. 2569 14:15");
  });

  it("treats a bare date as noon local time", () => {
    assert.equal(formatThaiDateTime("2026-12-05"), "5 ธ.ค. 2569 12:00");
  });
});

describe("formatBaht", () => {
  it("formats integers with grouping separators and a baht suffix", () => {
    assert.equal(formatBaht(4500), "4,500 บาท");
    assert.equal(formatBaht(0), "0 บาท");
    assert.equal(formatBaht(1234567), "1,234,567 บาท");
  });

  it("keeps the sign and decimal as produced by th-TH locale", () => {
    assert.equal(formatBaht(-100), "-100 บาท");
    assert.equal(formatBaht(180.5), "180.5 บาท");
  });
});

describe("toInputDate", () => {
  it("formats a Date as yyyy-mm-dd in local time", () => {
    assert.equal(toInputDate(new Date(2026, 0, 5, 12, 0, 0)), "2026-01-05");
    assert.equal(toInputDate(new Date(2026, 11, 31, 8, 30, 0)), "2026-12-31");
  });
});

describe("addDays", () => {
  it("returns today at local noon when the offset is zero", () => {
    const result = addDays(0);
    const today = new Date();
    assert.equal(result.getFullYear(), today.getFullYear());
    assert.equal(result.getMonth(), today.getMonth());
    assert.equal(result.getDate(), today.getDate());
    assert.equal(result.getHours(), 12);
    assert.equal(result.getMinutes(), 0);
    assert.equal(result.getSeconds(), 0);
    assert.equal(result.getMilliseconds(), 0);
  });

  it("matches toInputDate for a positive and negative offset", () => {
    const expected = (days: number) => {
      const date = new Date();
      date.setHours(12, 0, 0, 0);
      date.setDate(date.getDate() + days);
      const year = date.getFullYear();
      const month = String(date.getMonth() + 1).padStart(2, "0");
      const day = String(date.getDate()).padStart(2, "0");
      return `${year}-${month}-${day}`;
    };
    assert.equal(toInputDate(addDays(1)), expected(1));
    assert.equal(toInputDate(addDays(-3)), expected(-3));
  });

  it("crosses the end of the current month", () => {
    const today = addDays(0);
    const lastDay = new Date(today.getFullYear(), today.getMonth() + 1, 0, 12, 0, 0, 0);
    const daysToEnd = Math.round((lastDay.getTime() - today.getTime()) / 86_400_000);
    const monthEnd = addDays(daysToEnd);
    assert.equal(monthEnd.getFullYear(), lastDay.getFullYear());
    assert.equal(monthEnd.getMonth(), lastDay.getMonth());
    assert.equal(monthEnd.getDate(), lastDay.getDate());

    const nextMonth = addDays(daysToEnd + 1);
    assert.equal(nextMonth.getDate(), 1);
    assert.equal(nextMonth.getMonth(), (today.getMonth() + 1) % 12);
  });
});
