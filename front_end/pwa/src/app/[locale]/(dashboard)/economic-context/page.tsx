import {ObservationPage} from "@/features/workspace/observation-page";

export default function Page() {
  return <ObservationPage domain="ECONOMIC" metrics={[
    {metric: "BUSINESS_COST_INFLATION", kind: "rate"},
    {metric: "SELLING_PRICE_CHANGE", kind: "rate"},
    {metric: "COST_DRIVER_INFLATION", kind: "rate"}
  ]} />;
}
