"use client";

import { useState } from "react";

import { ApiClientError, donations } from "@/lib/api";

const PRESETS_PENCE = [1000, 2500, 5000, 10000] as const;

function poundsToPence(raw: string): number | null {
  const n = Number(raw.replace(/,/g, "").trim());
  if (!Number.isFinite(n) || n <= 0) return null;
  return Math.round(n * 100);
}

export default function DonateForm() {
  const [preset, setPreset] = useState<number | "custom">(2500);
  const [customPounds, setCustomPounds] = useState("");
  const [email, setEmail] = useState("");
  const [message, setMessage] = useState("");
  const [giftAid, setGiftAid] = useState(false);
  const [donorName, setDonorName] = useState("");
  const [addressLine1, setAddressLine1] = useState("");
  const [addressCity, setAddressCity] = useState("");
  const [addressPostcode, setAddressPostcode] = useState("");
  const [state, setState] = useState<"idle" | "submitting" | "error">("idle");
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [banner, setBanner] = useState("");

  function amountPence(): number | null {
    if (preset !== "custom") return preset;
    return poundsToPence(customPounds);
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setFieldErrors({});
    setBanner("");
    const pence = amountPence();
    if (pence == null) {
      setFieldErrors({ amount_pence: "Enter a valid amount" });
      return;
    }
    setState("submitting");
    try {
      const { checkout_url } = await donations.checkout({
        amount_pence: pence,
        email: email.trim(),
        message: message.trim() || undefined,
        gift_aid: giftAid,
        donor_name: giftAid ? donorName.trim() : undefined,
        address_line1: giftAid ? addressLine1.trim() : undefined,
        address_city: giftAid ? addressCity.trim() : undefined,
        address_postcode: giftAid ? addressPostcode.trim() : undefined,
      });
      window.location.href = checkout_url;
    } catch (err) {
      setState("error");
      if (err instanceof ApiClientError && err.detail.fields) {
        setFieldErrors(err.detail.fields);
        setBanner(err.detail.message);
        return;
      }
      setBanner(
        err instanceof ApiClientError
          ? err.detail.message
          : "Something went wrong. Please try again.",
      );
    }
  }

  return (
    <form
      onSubmit={handleSubmit}
      className="bg-white border border-neutral-300 p-6 sm:p-10 rounded-xl shadow-sm flex flex-col gap-6"
    >
      {banner && (
        <p
          role="alert"
          className="text-sm text-red-800 bg-red-50 border border-red-200 px-4 py-3 rounded"
        >
          {banner}
        </p>
      )}

      <div>
        <p className="text-xs font-bold uppercase tracking-widest text-neutral-700 mb-3">
          Amount (GBP)
        </p>
        <div className="flex flex-wrap gap-2 mb-3">
          {PRESETS_PENCE.map((p) => (
            <button
              key={p}
              type="button"
              disabled={state === "submitting"}
              onClick={() => setPreset(p)}
              className={`px-4 py-2 text-sm font-semibold border transition-colors ${
                preset === p
                  ? "bg-neutral-900 text-white border-neutral-900"
                  : "bg-white text-neutral-900 border-neutral-300 hover:border-primary"
              }`}
            >
              £{(p / 100).toFixed(0)}
            </button>
          ))}
          <button
            type="button"
            disabled={state === "submitting"}
            onClick={() => setPreset("custom")}
            className={`px-4 py-2 text-sm font-semibold border transition-colors ${
              preset === "custom"
                ? "bg-neutral-900 text-white border-neutral-900"
                : "bg-white text-neutral-900 border-neutral-300 hover:border-primary"
            }`}
          >
            Other
          </button>
        </div>
        {preset === "custom" && (
          <div className="flex flex-col gap-2 max-w-xs">
            <label htmlFor="donate-custom" className="sr-only">
              Custom amount in pounds
            </label>
            <div className="flex items-center gap-2">
              <span className="text-neutral-700 font-semibold">£</span>
              <input
                id="donate-custom"
                type="text"
                inputMode="decimal"
                value={customPounds}
                onChange={(e) => setCustomPounds(e.target.value)}
                placeholder="0.00"
                disabled={state === "submitting"}
                className="flex-1 px-4 py-3 border border-neutral-300 text-sm focus:outline-none focus:ring-2 focus:ring-primary"
              />
            </div>
          </div>
        )}
        {fieldErrors.amount_pence && (
          <p className="text-xs text-red-700 mt-2">{fieldErrors.amount_pence}</p>
        )}
      </div>

      <div className="flex flex-col gap-2">
        <label
          htmlFor="donate-email"
          className="text-xs font-bold uppercase tracking-widest text-neutral-700"
        >
          Email
        </label>
        <input
          id="donate-email"
          type="email"
          required
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          disabled={state === "submitting"}
          className="px-4 py-3 border border-neutral-300 text-sm focus:outline-none focus:ring-2 focus:ring-primary"
        />
        {fieldErrors.email && (
          <p className="text-xs text-red-700">{fieldErrors.email}</p>
        )}
      </div>

      <div className="flex flex-col gap-2">
        <label
          htmlFor="donate-message"
          className="text-xs font-bold uppercase tracking-widest text-neutral-700"
        >
          Message{" "}
          <span className="font-normal normal-case tracking-normal text-neutral-500">
            (optional)
          </span>
        </label>
        <textarea
          id="donate-message"
          rows={3}
          value={message}
          onChange={(e) => setMessage(e.target.value)}
          disabled={state === "submitting"}
          className="px-4 py-3 border border-neutral-300 text-sm resize-y focus:outline-none focus:ring-2 focus:ring-primary"
        />
      </div>

      <div className="border border-neutral-200 rounded-lg p-4 sm:p-5 space-y-4 bg-surface">
        <label className="flex gap-3 items-start cursor-pointer">
          <input
            type="checkbox"
            checked={giftAid}
            onChange={(e) => setGiftAid(e.target.checked)}
            disabled={state === "submitting"}
            className="mt-1 w-4 h-4 text-primary focus:ring-primary"
          />
          <span className="text-sm text-neutral-800 leading-relaxed">
            <span className="font-semibold block mb-1">
              Gift Aid this donation
            </span>
            If you&apos;re a UK taxpayer, Gift Aid means we can claim an extra
            25p for every £1 you give, at no cost to you.
          </span>
        </label>

        {giftAid && (
          <div className="space-y-4 pt-2 border-t border-neutral-200">
            <p className="text-xs text-neutral-600 leading-relaxed">
              I confirm that Pag-Asa Centre (Registered Charity No. 1122150) can
              treat all donations I make from the date of this declaration as Gift
              Aid. I am a UK taxpayer and understand that if I pay less Income Tax
              and/or Capital Gains Tax than the amount of Gift Aid claimed on all
              my donations in that tax year, it is my responsibility to pay any
              difference.
            </p>
            <div className="grid sm:grid-cols-2 gap-4">
              <div className="flex flex-col gap-2 sm:col-span-2">
                <label
                  htmlFor="donate-name"
                  className="text-xs font-bold uppercase tracking-widest text-neutral-700"
                >
                  Full name
                </label>
                <input
                  id="donate-name"
                  type="text"
                  required={giftAid}
                  value={donorName}
                  onChange={(e) => setDonorName(e.target.value)}
                  className="px-4 py-3 border border-neutral-300 text-sm focus:outline-none focus:ring-2 focus:ring-primary"
                />
                {fieldErrors.donor_name && (
                  <p className="text-xs text-red-700">{fieldErrors.donor_name}</p>
                )}
              </div>
              <div className="flex flex-col gap-2 sm:col-span-2">
                <label
                  htmlFor="donate-line1"
                  className="text-xs font-bold uppercase tracking-widest text-neutral-700"
                >
                  Address line 1
                </label>
                <input
                  id="donate-line1"
                  type="text"
                  required={giftAid}
                  value={addressLine1}
                  onChange={(e) => setAddressLine1(e.target.value)}
                  className="px-4 py-3 border border-neutral-300 text-sm focus:outline-none focus:ring-2 focus:ring-primary"
                />
                {fieldErrors.address_line1 && (
                  <p className="text-xs text-red-700">
                    {fieldErrors.address_line1}
                  </p>
                )}
              </div>
              <div className="flex flex-col gap-2">
                <label
                  htmlFor="donate-city"
                  className="text-xs font-bold uppercase tracking-widest text-neutral-700"
                >
                  Town / city
                </label>
                <input
                  id="donate-city"
                  type="text"
                  required={giftAid}
                  value={addressCity}
                  onChange={(e) => setAddressCity(e.target.value)}
                  className="px-4 py-3 border border-neutral-300 text-sm focus:outline-none focus:ring-2 focus:ring-primary"
                />
                {fieldErrors.address_city && (
                  <p className="text-xs text-red-700">
                    {fieldErrors.address_city}
                  </p>
                )}
              </div>
              <div className="flex flex-col gap-2">
                <label
                  htmlFor="donate-postcode"
                  className="text-xs font-bold uppercase tracking-widest text-neutral-700"
                >
                  Postcode
                </label>
                <input
                  id="donate-postcode"
                  type="text"
                  required={giftAid}
                  value={addressPostcode}
                  onChange={(e) => setAddressPostcode(e.target.value)}
                  className="px-4 py-3 border border-neutral-300 text-sm focus:outline-none focus:ring-2 focus:ring-primary"
                />
                {fieldErrors.address_postcode && (
                  <p className="text-xs text-red-700">
                    {fieldErrors.address_postcode}
                  </p>
                )}
              </div>
            </div>
          </div>
        )}
      </div>

      <button
        type="submit"
        disabled={state === "submitting"}
        className="px-10 py-4 bg-primary text-white font-bold uppercase tracking-widest text-sm hover:bg-neutral-900 transition-colors disabled:opacity-60"
      >
        {state === "submitting" ? "Redirecting to payment…" : "Continue to payment"}
      </button>
    </form>
  );
}