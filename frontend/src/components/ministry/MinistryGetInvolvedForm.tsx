"use client";

import { useState } from "react";
import Link from "next/link";

import { ApiClientError, ministryInterest } from "@/lib/api";

type Props = {
  ministryId: string;
  ministryName: string;
};

type FormState = "idle" | "submitting" | "thanks" | "delivery_error";

export default function MinistryGetInvolvedForm({
  ministryId,
  ministryName,
}: Props) {
  const [state, setState] = useState<FormState>("idle");
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});

  async function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setFieldErrors({});
    setState("submitting");

    const fd = new FormData(e.currentTarget);
    const body = {
      ministry_id: ministryId,
      name: String(fd.get("name") || "").trim(),
      email: String(fd.get("email") || "").trim(),
      phone: String(fd.get("phone") || "").trim(),
      message: String(fd.get("message") || "").trim(),
    };

    try {
      await ministryInterest.submit(body);
      setState("thanks");
    } catch (err) {
      if (err instanceof ApiClientError && err.detail.code === "delivery_failed") {
        setState("delivery_error");
        return;
      }
      if (err instanceof ApiClientError && err.detail.fields) {
        setFieldErrors(err.detail.fields);
        setState("idle");
        return;
      }
      setState("delivery_error");
    }
  }

  if (state === "thanks") {
    return (
      <div className="bg-white border border-neutral-300 p-8 sm:p-12 rounded-xl shadow-sm text-center">
        <h2 className="text-2xl sm:text-3xl font-bold text-neutral-900 mb-4">
          Thank you
        </h2>
        <p className="text-neutral-600 leading-relaxed max-w-lg mx-auto">
          Your interest in  <strong>{ministryName}</strong> has been sent to the
          ministry leaders. They&apos;ll be in touch soon.
        </p>
        <Link
          href={`/ministry/${ministryId}`}
          className="inline-block mt-8 px-8 py-3 bg-neutral-900 text-white font-bold uppercase tracking-widest text-sm hover:bg-primary transition-colors"
        >
          Back to ministry
        </Link>
      </div>
    );
  }

  return (
    <form
      onSubmit={handleSubmit}
      className="bg-white border border-neutral-300 p-6 sm:p-10 rounded-xl shadow-sm flex flex-col gap-5"
    >
      {state === "delivery_error" && (
        <p
          role="alert"
          className="text-sm text-red-800 bg-red-50 border border-red-200 px-4 py-3 rounded"
        >
          We couldn&apos;t deliver your message right now. Please try again in a
          little while.
        </p>
      )}

      <div className="grid grid-cols-1 sm:grid-cols-2 gap-5">
        <div className="flex flex-col gap-2">
          <label
            htmlFor="gi-name"
            className="text-xs font-bold uppercase tracking-widest text-neutral-700"
          >
            Name
          </label>
          <input
            id="gi-name"
            type="text"
            name="name"
            required
            disabled={state === "submitting"}
            className="px-4 py-3 bg-white border border-neutral-300 text-neutral-900 text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary disabled:opacity-60"
          />
          {fieldErrors.name && (
            <p className="text-xs text-red-700">{fieldErrors.name}</p>
          )}
        </div>
        <div className="flex flex-col gap-2">
          <label
            htmlFor="gi-email"
            className="text-xs font-bold uppercase tracking-widest text-neutral-700"
          >
            Email
          </label>
          <input
            id="gi-email"
            type="email"
            name="email"
            required
            disabled={state === "submitting"}
            className="px-4 py-3 bg-white border border-neutral-300 text-neutral-900 text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary disabled:opacity-60"
          />
          {fieldErrors.email && (
            <p className="text-xs text-red-700">{fieldErrors.email}</p>
          )}
        </div>
      </div>

      <div className="flex flex-col gap-2">
        <label
          htmlFor="gi-phone"
          className="text-xs font-bold uppercase tracking-widest text-neutral-700"
        >
          Phone <span className="font-normal normal-case tracking-normal text-neutral-500">(optional)</span>
        </label>
        <input
          id="gi-phone"
          type="tel"
          name="phone"
          disabled={state === "submitting"}
          className="px-4 py-3 bg-white border border-neutral-300 text-neutral-900 text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary disabled:opacity-60"
        />
        {fieldErrors.phone && (
          <p className="text-xs text-red-700">{fieldErrors.phone}</p>
        )}
      </div>

      <div className="flex flex-col gap-2">
        <label
          htmlFor="gi-message"
          className="text-xs font-bold uppercase tracking-widest text-neutral-700"
        >
          Message <span className="font-normal normal-case tracking-normal text-neutral-500">(optional)</span>
        </label>
        <textarea
          id="gi-message"
          name="message"
          rows={5}
          disabled={state === "submitting"}
          className="px-4 py-3 bg-white border border-neutral-300 text-neutral-900 text-sm focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary disabled:opacity-60 resize-y"
        />
        {fieldErrors.message && (
          <p className="text-xs text-red-700">{fieldErrors.message}</p>
        )}
      </div>

      <button
        type="submit"
        disabled={state === "submitting"}
        className="mt-2 px-10 py-4 bg-neutral-900 text-white font-bold uppercase tracking-widest text-sm hover:bg-primary transition-colors disabled:opacity-60 disabled:cursor-not-allowed"
      >
        {state === "submitting" ? "Sending…" : "Submit"}
      </button>
    </form>
  );
}