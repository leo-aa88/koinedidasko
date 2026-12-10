import { Fragment, type ReactNode } from "react";

import type { FormationTable as FormationTableData, FormRow } from "../api/types";
import { Greek, RichText } from "./Greek";

const KNOWN_KINDS = new Set(["preverb", "augment", "reduplication", "stem", "tense", "vowel", "ending", "whole"]);

/**
 * The frame of every conjugation table: a caption, a row of column heads and
 * a container that scrolls sideways by itself on a narrow screen, so the page
 * never does. The verb page and the lesson steps share it.
 */
export function ParadigmTable({
  caption,
  label,
  columns,
  className,
  testId,
  children,
}: {
  caption: ReactNode;
  /** What a screen reader calls the scrolling group. */
  label: string;
  columns: string[];
  className?: string;
  testId?: string;
  children: ReactNode;
}) {
  return (
    <div className="table-scroll" tabIndex={0} role="group" aria-label={label} data-testid={testId}>
      <table className={className ? `paradigm__table ${className}` : "paradigm__table"}>
        <caption>{caption}</caption>
        <thead>
          <tr>
            {columns.map((column) => (
              <th key={column} scope="col">
                {column}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>{children}</tbody>
      </table>
    </div>
  );
}

/** The subject pronouns of a person; an asterisk marks one the New Testament never has as a subject. */
export function PronounCell({ pronouns }: { pronouns: FormRow["pronouns"] }) {
  return (
    <td className="paradigm__pronoun">
      {(pronouns ?? []).map((pronoun, index) => (
        <Fragment key={pronoun.form}>
          {index > 0 ? (
            <span className="paradigm__pronoun-sep" aria-hidden="true">
              {" / "}
            </span>
          ) : null}
          <span className="paradigm__pronoun-one">
            <Greek>{pronoun.form}</Greek>
            {pronoun.attested ? null : (
              <>
                <sup aria-hidden="true">*</sup>
                <span className="sr-only"> (regular form, not in the New Testament)</span>
              </>
            )}
          </span>
        </Fragment>
      ))}
    </td>
  );
}

/**
 * The model paradigm of a lesson step (ADR 0014). Every Greek string in it
 * comes from the server, which takes it from the validated forms of the
 * course; nothing is spelled here. The pieces keep the colours of the verb
 * pieces, and each has its name for a screen reader and on hover.
 */
export function FormationTable({ table }: { table: FormationTableData }) {
  const rows = table.rows ?? [];
  const fresh = rows.filter((row) => row.new).length;
  // Rows are told apart only when the table holds both: in a table of nothing
  // but new forms, or of none, every row looks the same.
  const mixed = fresh > 0 && fresh < rows.length;
  const columns = ["Person", "Pronoun", ...(table.column ? [table.column] : []), "Form", "Meaning"];
  return (
    <figure className="formation">
      <ParadigmTable
        caption={<RichText text={table.title} />}
        label={`${table.title}: the forms (scrolls sideways on small screens)`}
        columns={columns}
        className="formation__table"
        testId="formation-table"
      >
        {rows.map((row) => {
          const marked = mixed && row.new;
          return (
            <tr
              key={row.formId}
              className={marked ? "formation__row formation__row--new" : mixed ? "formation__row formation__row--known" : "formation__row"}
              data-pn={row.pn}
              data-new={row.new ? "true" : "false"}
            >
              <th scope="row">
                {row.person}
                {marked ? <span className="formation__new">new</span> : null}
              </th>
              <PronounCell pronouns={row.pronouns} />
              {table.column ? (
                <td className="formation__pieces">
                  {(row.pieces ?? []).map((piece, index) => (
                    <span
                      key={index}
                      className={`formation__piece brick--${KNOWN_KINDS.has(piece.kind) ? piece.kind : "plain"}`}
                      title={piece.label}
                      data-kind={piece.kind}
                    >
                      <Greek>{piece.text}</Greek>
                      <span className="sr-only"> ({piece.label})</span>
                    </span>
                  ))}
                </td>
              ) : null}
              <td className="formation__form">
                <Greek>{row.surface}</Greek>
                {row.voiceNote ? <span className="tag tag--plain paradigm__voice">{row.voiceNote}</span> : null}
                {/* Where the table is too narrow for a column of its own, the meaning stands under the form. */}
                <span className="formation__meaning-inline">{row.english}</span>
              </td>
              <td className="formation__meaning">{row.english}</td>
            </tr>
          );
        })}
      </ParadigmTable>
      {mixed ? <figcaption className="formation__note">The rows marked “new” are the forms this step adds.</figcaption> : null}
    </figure>
  );
}
