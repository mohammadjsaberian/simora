import {ObservationPage} from "@/features/workspace/observation-page";
export default function Page() {return <ObservationPage domain="COST" metrics={[{metric: "FIXED_COST", kind: "money"}, {metric: "DIRECT_COST", kind: "money"}]} />;}
