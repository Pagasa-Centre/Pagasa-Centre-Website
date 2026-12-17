import type { Metadata } from "next";

import Navbar from "@/components/layout/Navbar";
import Footer from "@/components/layout/Footer";
import DonateForm from "@/components/donate/DonateForm";

export const metadata: Metadata = {
  title: "Donate - Pagasa Centre",
  description:
    "Give to Pag-Asa Centre. Support our church with a one-off donation online. Registered Charity No. 1122150.",
};

export default function DonatePage() {
  return (
    <>
      <Navbar />
      <main className="bg-surface pt-[120px] pb-20 lg:pb-28">
        <div className="max-w-2xl mx-auto px-4 sm:px-6 lg:px-8">
          <p className="text-primary uppercase tracking-widest text-sm font-semibold mb-3">
            Give
          </p>
          <h1 className="text-4xl sm:text-5xl font-extrabold text-neutral-900 leading-tight mb-4">
            Donate
          </h1>
          <p className="text-neutral-600 mb-10 leading-relaxed">
            Your generosity helps Pag-Asa Centre serve our community. You will
            complete payment securely on Stripe. Registered Charity No. 1122150.
          </p>
          <DonateForm />
        </div>
      </main>
      <Footer />
    </>
  );
}