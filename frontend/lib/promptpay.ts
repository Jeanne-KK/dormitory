/**
 * PromptPay QR payload (EMV QRCPS Merchant Presented Mode) per the Bank of
 * Thailand standard. Scannable by Thai mobile banking apps.
 *
 * Format reference: dtinth/promptpay-qr (MIT) —
 * https://github.com/dtinth/promptpay-qr
 */

const ID_PAYLOAD_FORMAT = "00";
const ID_POI_METHOD = "01";
const ID_MERCHANT_INFORMATION_BOT = "29";
const ID_COUNTRY_CODE = "58";
const ID_TRANSACTION_CURRENCY = "53";
const ID_TRANSACTION_AMOUNT = "54";
const ID_CRC = "63";

const PAYLOAD_FORMAT_EMV_MERCHANT_PRESENTED = "01";
const POI_METHOD_STATIC = "11";
const POI_METHOD_DYNAMIC = "12";
const MERCHANT_INFORMATION_TEMPLATE_ID_GUID = "00";
const BOT_ID_MERCHANT_PHONE_NUMBER = "01";
const BOT_ID_MERCHANT_TAX_ID = "02";
const BOT_ID_MERCHANT_EWALLET_ID = "03";
const GUID_PROMPTPAY = "A000000677010111";
const TRANSACTION_CURRENCY_THB = "764";
const COUNTRY_CODE_TH = "TH";

function f(id: string, value: string): string {
  const length = String(value.length).padStart(2, "0");
  return `${id}${length}${value}`;
}

function sanitizeTarget(id: string): string {
  return id.replace(/[^0-9]/g, "");
}

function formatTarget(id: string): string {
  const numbers = sanitizeTarget(id);
  if (numbers.length >= 13) return numbers;
  return (`0000000000000` + numbers.replace(/^0/, "66")).slice(-13);
}

/** CRC-16/CCITT-FALSE: poly 0x1021, init 0xFFFF, no reflection. */
export function crc16(input: string): number {
  let crc = 0xffff;
  for (let i = 0; i < input.length; i += 1) {
    crc ^= input.charCodeAt(i) << 8;
    for (let bit = 0; bit < 8; bit += 1) {
      if (crc & 0x8000) {
        crc = ((crc << 1) ^ 0x1021) & 0xffff;
      } else {
        crc = (crc << 1) & 0xffff;
      }
    }
  }
  return crc;
}

function formatCrc(crcValue: number): string {
  return crcValue.toString(16).toUpperCase().padStart(4, "0");
}

function formatAmount(amountBaht: number): string {
  return amountBaht.toFixed(2);
}

/**
 * Builds the QR payload for a PromptPay ID. `amountBaht` null produces a
 * static QR (no amount prefill); a number produces a dynamic QR.
 */
export function buildPromptPayPayload(promptPayId: string, amountBaht: number | null): string {
  const target = sanitizeTarget(promptPayId);
  const targetType =
    target.length >= 15
      ? BOT_ID_MERCHANT_EWALLET_ID
      : target.length >= 13
        ? BOT_ID_MERCHANT_TAX_ID
        : BOT_ID_MERCHANT_PHONE_NUMBER;
  const hasAmount = amountBaht !== null && Number.isFinite(amountBaht) && amountBaht > 0;

  const parts = [
    f(ID_PAYLOAD_FORMAT, PAYLOAD_FORMAT_EMV_MERCHANT_PRESENTED),
    f(ID_POI_METHOD, hasAmount ? POI_METHOD_DYNAMIC : POI_METHOD_STATIC),
    f(
      ID_MERCHANT_INFORMATION_BOT,
      f(MERCHANT_INFORMATION_TEMPLATE_ID_GUID, GUID_PROMPTPAY) + f(targetType, formatTarget(target)),
    ),
    f(ID_COUNTRY_CODE, COUNTRY_CODE_TH),
    f(ID_TRANSACTION_CURRENCY, TRANSACTION_CURRENCY_THB),
    hasAmount ? f(ID_TRANSACTION_AMOUNT, formatAmount(amountBaht as number)) : "",
  ];
  const dataToCrc = parts.join("") + ID_CRC + "04";
  parts.push(f(ID_CRC, formatCrc(crc16(dataToCrc))));
  return parts.join("");
}
