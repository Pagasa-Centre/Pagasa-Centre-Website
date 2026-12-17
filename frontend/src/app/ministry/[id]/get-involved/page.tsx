import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";

import Navbar from "@/components/layout/Navbar";
import Footer from "@/components/layout/Footer";
import MinistryGetInvolvedForm from "@/components/ministry/MinistryGetInvolvedForm";
import { getMinistryById, ministries } from "@/lib/ministries";

type Params = { id: string };

export function generateStaticParams(): Params[] {
  return ministries.map((m) => ({ id: m.id }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<Params>;
}): Promise<Metadata> {
  const { id } = await params;
  const ministry = getMinistryById(id);
  if (!ministry) {
    return { title: "Ministry Not Found - Pagasa Centre" };
  }
  return {
    title: `Get Involved — ${ministry.name} - Pagasa Centre`,
    description: `Express your interest in serving with ${ministry.name}.`,
  };
}

export default async function MinistryGetInvolvedPage({
  params,
}: {
  params: Promise<Params>;
}) {
  const { id } = await params;
  const ministry = getMinistryById(id);
  if (!ministry) notFound();

  const open = Boolean(ministry.getInvolvedHref);

  return (
    <>
      <Navbar />
      <main className="bg-surface pt-[120px] pb-20 lg:pb-28">
        <div className="max-w-3xl mx-auto px-4 sm:px-6 lg:px-8">
          <p className="text-primary uppercase tracking-widest text-sm font-semibold mb-3">
            Get involved
          </p>
          <h1 className="text-4xl sm:text-5xl font-extrabold text-neutral-900 leading-tight mb-4">
            {ministry.name}
          </h1>
          <p className="text-neutral-600 mb-10 leading-relaxed">
            Share your details and a ministry leader will get back to you.
          </p>

          {open ? (
            <MinistryGetInvolvedForm
              ministryId={ministry.id}
              ministryName={ministry.name}
            />
          ) : (
            <div className="bg-white border border-neutral-300 p-8 sm:p-12 rounded-xl shadow-sm text-center">
              <h2 className="text-2xl font-bold text-neutral-900 mb-4">
                Not open yet
              </h2>
              <p className="text-neutral-600 leading-relaxed max-w-lg mx-auto">
                We&apos;re not accepting Get Involved submissions for this
                ministry online just yet. Please speak to your cell leader or
                contact the church office.
              </p>
              <Link
                href={`/ministry/${ministry.id}`}
                className="inline-block mt-8 px-8 py-3 bg-neutral-900 text-white font-bold uppercase tracking-widest text-sm hover:bg-primary transition-colors"
              >
                Back to ministry
              </Link>
            </div>
          )}
        </div>
      </main>
      <Footer />
    </>
  );
}