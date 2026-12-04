import { Analytics } from "@vercel/analytics/react";
import { useLocation } from "react-router-dom";

/** Tracks page views on client-side navigations (Vite SPA on Vercel). */
export function VercelAnalytics() {
  const { pathname } = useLocation();
  return <Analytics path={pathname} route={pathname} />;
}
