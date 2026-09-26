import {redirect} from "@/i18n/navigation";

export default async function Home({params}: {params: Promise<{locale: "en-US" | "fa-IR"}>}) {
  const {locale} = await params;
  redirect({href: "/entry", locale});
}
