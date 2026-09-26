import {renderToStaticMarkup} from "react-dom/server";
import {describe, expect, it} from "vitest";
import {GlassMultiChoice, toggleMultiChoiceValue} from "./glass-multi-choice";

describe("GlassMultiChoice", () => {
  it("selects an unselected choice without changing existing answers", () => {
    const current = ["SOCIAL"];
    expect(toggleMultiChoiceValue(current, "SEARCH")).toEqual(["SOCIAL", "SEARCH"]);
    expect(current).toEqual(["SOCIAL"]);
  });

  it("deselects a selected choice", () => {
    expect(toggleMultiChoiceValue(["SOCIAL", "SEARCH"], "SOCIAL")).toEqual(["SEARCH"]);
  });

  it("renders accessible styled buttons with visible selected state", () => {
    const html = renderToStaticMarkup(
      <GlassMultiChoice
        ariaLabel="Channels"
        options={[{value: "SOCIAL", label: "Social"}, {value: "SEARCH", label: "Search"}]}
        value={["SOCIAL"]}
        onValueChange={() => undefined}
      />
    );
    expect(html).toContain('role="group"');
    expect(html).toContain('aria-pressed="true"');
    expect(html).toContain('aria-pressed="false"');
    expect(html).not.toContain("<select");
  });

  it("disables additional choices at the configured maximum", () => {
    const html = renderToStaticMarkup(
      <GlassMultiChoice
        options={[{value: "A", label: "A"}, {value: "B", label: "B"}, {value: "C", label: "C"}, {value: "D", label: "D"}]}
        value={["A", "B", "C"]}
        maxSelections={3}
        onValueChange={() => undefined}
      />
    );
    expect(html).toContain('<button type="button" aria-pressed="false" disabled=""');
  });
});
