import type { ReactNode } from "react";
import { LogoMark } from "@/components/logo-mark";
import {
  MONID_AFFILIATE_URL,
  MONID_NAME,
  MONID_TAGLINE,
  SANDBOX_KIT_DOCS,
  SANDBOX_KIT_NAME,
  SANDBOX_KIT_TAGLINE,
  SITE_CONTACT_EMAIL,
} from "@/lib/site";

const MONID_LOGO_URL = "https://monid.ai/favicon.ico";

const OPEN_SLOT_DESCRIPTION = "Open slot — email to request.";

function featuredSlotMailto(): string {
  const subject = encodeURIComponent(
    "Featured slot request — sandbox.directory",
  );
  return `mailto:${SITE_CONTACT_EMAIL}?subject=${subject}`;
}

function FeaturedProjectSlot({
  href,
  external,
  logo,
  title,
  description,
  actionLabel,
  variant = "filled",
  sponsored,
  titleMono,
}: {
  href: string;
  external?: boolean;
  logo: ReactNode;
  title: string;
  description: string;
  actionLabel: string;
  variant?: "filled" | "dashed";
  sponsored?: boolean;
  titleMono?: boolean;
}) {
  const isDashed = variant === "dashed";

  const titleClass = titleMono
    ? "font-mono tracking-[-0.03em]"
    : "tracking-[-0.02em]";

  return (
    <li className="min-w-0">
      <a
        href={href}
        {...(external
          ? {
              target: "_blank",
              rel: sponsored
                ? "noopener noreferrer sponsored"
                : "noopener noreferrer",
            }
          : undefined)}
        className={`group sk-interactive-focus relative flex w-full items-center gap-2 bg-sk-elevated/80 py-2 pl-2 pr-10 transition-[background-color] duration-200 sm:gap-2.5 sm:py-2 sm:pl-2.5 sm:pr-12 ${
          isDashed ? "hover:bg-sk-elevated" : "hover:bg-sk-accent/80"
        }`}
        aria-label={
          external
            ? `${title}, ${description} — ${actionLabel}`
            : `${title} — ${actionLabel}`
        }
      >
        <span className="shrink-0">{logo}</span>

        <span className="flex min-w-0 flex-1 flex-col items-start gap-px">
          <span
            className={`max-w-full truncate text-left text-[0.75rem] font-[520] leading-tight text-sk-fg sm:text-[0.8125rem] ${titleClass}`}
          >
            {title}
          </span>
          <p className="max-w-full truncate whitespace-nowrap text-left text-[0.625rem] font-[450] leading-tight tracking-[-0.01em] text-sk-muted sm:text-[0.6875rem]">
            {description}
          </p>
        </span>

        <span
          className="absolute top-2 right-2 font-mono text-[0.625rem] leading-none text-sk-muted-2 transition-colors group-hover:text-sk-muted sm:top-2 sm:right-2.5"
          aria-hidden
        >
          <span className="sm:hidden">{external ? "↗" : "✉"}</span>
          <span className="hidden items-center gap-0.5 sm:inline-flex">
            <span>{actionLabel}</span>
            <span>{external ? "↗" : "✉"}</span>
          </span>
        </span>
      </a>
    </li>
  );
}

function MonidLogo() {
  return (
    <img
      src={MONID_LOGO_URL}
      alt=""
      width={28}
      height={28}
      decoding="async"
      className="size-7 shrink-0 rounded-[5px] border border-sk-border bg-[#f5f5ee] object-contain p-0.5 sm:size-8"
    />
  );
}

function AddYoursLogo() {
  return (
    <span
      className="flex size-7 shrink-0 items-center justify-center rounded-[5px] border border-dashed border-sk-muted/40 bg-sk-bg/50 text-sk-muted-2 transition-colors group-hover:border-sk-muted/55 group-hover:text-sk-muted sm:size-8"
      aria-hidden
    >
      <svg
        width="12"
        height="12"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
      >
        <path d="M12 5v14M5 12h14" />
      </svg>
    </span>
  );
}

/**
 * 2×2 grid — slots 1–2: Sandbox Kit & Monid; 3–4: open email slots.
 */
export function FeaturedProjects() {
  const mailto = featuredSlotMailto();

  return (
    <section
      className="animate-hero-rise mt-4 w-full max-w-2xl sm:mt-5"
      style={{ animationDelay: "0.28s" }}
      aria-labelledby="featured-projects-heading"
    >
      <div className="mx-auto w-full max-w-xl">
        <h2
          id="featured-projects-heading"
          className="mb-1.5 text-left text-[0.6875rem] font-[450] tracking-[-0.015em] text-sk-muted-2"
        >
          Featured
        </h2>
        <div className="overflow-hidden rounded-lg border border-sk-border bg-sk-border shadow-[inset_0_1px_0_0_rgb(245_245_238/0.04)]">
          <ul className="grid list-none grid-cols-2 items-start gap-px">
          <FeaturedProjectSlot
            href={SANDBOX_KIT_DOCS}
            external
            title={SANDBOX_KIT_NAME}
            description={SANDBOX_KIT_TAGLINE}
            actionLabel="Docs"
            logo={
              <LogoMark
                title={SANDBOX_KIT_NAME}
                className="size-7 shrink-0 rounded-[5px] sm:size-8"
              />
            }
          />
          <FeaturedProjectSlot
            href={MONID_AFFILIATE_URL}
            external
            sponsored
            titleMono
            title={MONID_NAME}
            description={MONID_TAGLINE}
            actionLabel="Visit"
            logo={<MonidLogo />}
          />
          {[1, 2].map((slot) => (
            <FeaturedProjectSlot
              key={`featured-open-${slot}`}
              href={mailto}
              variant="dashed"
              title="Add yours"
              description={OPEN_SLOT_DESCRIPTION}
              actionLabel="Email"
              logo={<AddYoursLogo />}
            />
          ))}
          </ul>
        </div>
      </div>
    </section>
  );
}
