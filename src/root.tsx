import { Outlet } from "react-router-dom";
import { VercelAnalytics } from "@/components/vercel-analytics";

export function Root() {
  return (
    <>
      <Outlet />
      <VercelAnalytics />
    </>
  );
}
