export type UtilityRates = {
  waterPerUnit: number;
  electricPerUnit: number;
  commonFee: number;
};

export type BillBreakdown = {
  rent: number;
  water: number;
  electric: number;
  common: number;
  total: number;
  waterUnits: number;
  electricUnits: number;
};

export function meterUnits(previous: number, current: number): number {
  if (current < previous) return 0;
  return current - previous;
}

export function computeUtilityCharge(units: number, ratePerUnit: number): number {
  if (units <= 0 || ratePerUnit <= 0) return 0;
  return units * ratePerUnit;
}

export function computeRoomBill(input: {
  rent: number;
  waterPrev: number;
  waterCurrent: number;
  electricPrev: number;
  electricCurrent: number;
  rates: UtilityRates;
}): BillBreakdown {
  const waterUnits = meterUnits(input.waterPrev, input.waterCurrent);
  const electricUnits = meterUnits(input.electricPrev, input.electricCurrent);
  const water = computeUtilityCharge(waterUnits, input.rates.waterPerUnit);
  const electric = computeUtilityCharge(electricUnits, input.rates.electricPerUnit);
  const common = input.rates.commonFee;
  const rent = input.rent;
  const total = rent + water + electric + common;

  return { rent, water, electric, common, total, waterUnits, electricUnits };
}