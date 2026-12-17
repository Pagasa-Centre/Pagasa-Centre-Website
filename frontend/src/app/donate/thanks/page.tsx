import type { Metadata } from "next";
import Link from "next/link";

import Navbar from "@/components/layout/Navbar";
import Footer from "@/components/layout/Footer";

export const metadata: Metadata = {
  title: "Thank you - Pagasa Centre",
  description: "Thank you for your donation to Pag-Asa Centre.",
};

type Props = { searchParams: Promise<{ gift_aid?: string }> };

export default async function DonateThanksPage({ searchParams }: Props) {
  const { gift_aid } = await searchParams;
  const giftAidRecorded = gift_aid === "1";

  return (
    <>
      <Navbar />
      <main className="bg-surface pt-[120px] pb-20 lg:pb-28">
        <div className="max-w-2xl mx-auto px-4 sm:px-6 lg:px-8 text-center">
          <h1 className="text-4xl sm:text-5xl font-extrabold text-neutral-900 mb-6">
            Thank you
          </h1>
          <p className="text-neutral-600 leading-relaxed mb-4">
            We&apos;ve received your donation. God bless your generosity.
          </p>
          {giftAidRecorded && (
            <p className="text-neutral-600 leading-relaxed mb-4">
              Your Gift Aid declaration has been recorded for Pag-Asa Centre
              (Registered Charity No. 1122150).
            </p>
          )}
          <Link
            href="/"
            className="inline-block mt-8 px-8 py-3 bg-neutral-900 text-white font-bold uppercase tracking-widest text-sm hover:bg-primary transition-colors"
          >
            Back to home
          </Link>
        </div>
      </main>
      <Footer />
    </>
  );
}