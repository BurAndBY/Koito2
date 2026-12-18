import { Link } from "react-router";
import { Disc3 } from "lucide-react";

export function meta() {
  return [{ title: "Page Not Found - Koito" }];
}

export default function NotFound() {
  return (
    <main className="flex flex-col grow items-center justify-center w-full py-20 px-4 text-center gap-4">
      <Disc3 size={40} className="text-(--color-primary)" />
      <h1 className="header-font text-4xl font-bold">404</h1>
      <p className="text-sm text-(--color-fg-secondary) max-w-md">
        The page you&apos;re looking for doesn&apos;t exist or has been moved.
      </p>
      <Link
        to="/"
        className="px-4 py-2 text-sm rounded-(--border-radius) bg-(--color-bg-secondary) border border-(--color-bg-tertiary) hover:border-(--color-primary) transition-colors"
      >
        Back to Home
      </Link>
    </main>
  );
}
