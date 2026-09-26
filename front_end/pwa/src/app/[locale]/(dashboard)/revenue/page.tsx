import {ObservationPage} from "@/features/workspace/observation-page";
export default function Page() {return <ObservationPage domain="REVENUE" metrics={[{metric: "TOTAL_REVENUE", kind: "money"}, {metric: "OFFERING_REVENUE", kind: "money"}]} />;}
