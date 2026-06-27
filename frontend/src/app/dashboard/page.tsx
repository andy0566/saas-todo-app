import { redirect } from "next/navigation";

export default function DashboardPage() {
  redirect("/dashboard/todos?tenant=A");
}
