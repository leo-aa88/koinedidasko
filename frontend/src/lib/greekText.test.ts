import { describe, expect, it } from "vitest";

import { splitGreekRuns } from "./greekText";

const greek = (text: string) => splitGreekRuns(text).filter((run) => run.greek).map((run) => run.text);

describe("splitGreekRuns", () => {
  it("returns plain English as one run", () => {
    expect(splitGreekRuns("Pass the practice first.")).toEqual([{ text: "Pass the practice first.", greek: false }]);
    expect(splitGreekRuns("")).toEqual([]);
  });

  it("finds polytonic words inside prose and keeps everything else", () => {
    const runs = splitGreekRuns("Meet πιστεύω and λύω today.");
    expect(runs).toEqual([
      { text: "Meet ", greek: false },
      { text: "πιστεύω", greek: true },
      { text: " and ", greek: false },
      { text: "λύω", greek: true },
      { text: " today.", greek: false },
    ]);
    expect(runs.map((run) => run.text).join("")).toBe("Meet πιστεύω and λύω today.");
  });

  it("keeps stem and ending hyphens and the movable nu with the word", () => {
    expect(greek("λυ- + -ω → λύω")).toEqual(["λυ-", "-ω", "λύω"]);
    expect(greek("cited as -ουσι(ν), -ε(ν)")).toEqual(["-ουσι(ν)", "-ε(ν)"]);
  });

  it("leaves English punctuation outside the Greek", () => {
    expect(greek("its lemma (γράφω, “I write”) and the stem (γραφ-).")).toEqual(["γράφω", "γραφ-"]);
    expect(greek("as in ἐστίν.")).toEqual(["ἐστίν"]);
  });

  it("treats breathings, accents and iota subscript as part of the word", () => {
    expect(greek("ᾗ, εἰμί and αὐτῷ")).toEqual(["ᾗ", "εἰμί", "αὐτῷ"]);
    // decomposed input: alpha + combining acute stays one run
    expect(greek("x ά y")).toEqual(["ά"]);
  });
});
