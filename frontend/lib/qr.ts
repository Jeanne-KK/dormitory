import { toString as renderQr } from "qrcode";

export async function billQrSvg(text: string) {
  const svg = await renderQr(text, {
    type: "svg",
    margin: 1,
    errorCorrectionLevel: "M",
    color: {
      dark: "#1c1915",
      light: "#ffffff",
    },
    width: 280,
  });

  return svg.replace(/^\uFEFF?<\?xml[^>]*>\s*/i, "");
}
