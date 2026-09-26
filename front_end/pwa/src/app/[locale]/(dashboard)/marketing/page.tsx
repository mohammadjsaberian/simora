import {ObservationPage} from "@/features/workspace/observation-page";
export default function Page() {return <ObservationPage domain="MARKETING" metrics={[{metric: "MARKETING_SPEND", kind: "money"}, {metric: "LEADS", kind: "quantity", defaultUnit: "CONTACTS"}, {metric: "ACQUIRED_CUSTOMERS", kind: "quantity", defaultUnit: "CUSTOMER"}]} />;}
