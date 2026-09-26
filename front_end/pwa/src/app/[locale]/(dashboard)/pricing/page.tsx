import {ObservationPage} from "@/features/workspace/observation-page";
export default function Page() {return <ObservationPage domain="PRICING" metrics={[{metric: "EFFECTIVE_SELLING_PRICE", kind: "money"}, {metric: "EFFECTIVE_DIRECT_COST", kind: "money"}]} />;}
