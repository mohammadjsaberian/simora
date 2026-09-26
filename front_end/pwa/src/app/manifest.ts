import type {MetadataRoute} from "next";

export default function manifest(): MetadataRoute.Manifest {
  return {
    name: "Simora",
    short_name: "Simora",
    description: "Simora business workspace",
    start_url: "/fa-IR/entry",
    display: "standalone",
    background_color: "#f5f6fb",
    theme_color: "#7568f8",
    orientation: "portrait",
    icons: [
      {src: "/icon.svg", sizes: "any", type: "image/svg+xml", purpose: "any"},
      {src: "/icon.svg", sizes: "any", type: "image/svg+xml", purpose: "maskable"}
    ]
  };
}
