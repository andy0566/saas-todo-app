import Link from "next/link";

export default function Home() {
  return (
    <main className="flex min-h-screen flex-col items-center justify-center p-8">
      <div className="text-center space-y-6">
        <h1 className="text-4xl font-bold">SaaS Todo App</h1>
        <p className="text-lg text-muted-foreground">
          A multi-tenant todo application built with Next.js 15 and Go Fiber
        </p>
        <Link
          href="/dashboard/todos?tenant=A"
          className="inline-flex items-center justify-center rounded-md bg-primary px-6 py-3 text-sm font-medium text-primary-foreground hover:bg-primary/90"
        >
          Go to Dashboard →
        </Link>
      </div>
    </main>
  );
}
