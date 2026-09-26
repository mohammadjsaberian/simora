import {ObservationPage} from "@/features/workspace/observation-page";
export default function Page() {return <ObservationPage domain="DEMAND" metrics={[{metric: "ACTUAL_VOLUME", kind: "quantity", defaultUnit: "BUSINESS_ACTIVITY"}]} />;}
