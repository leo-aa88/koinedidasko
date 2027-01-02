import { Fragment, type ReactNode } from "react";

import type { BlockView, FormationTable as FormationTableData, FormRow, NominalCell, NominalTable as NominalTableData } from "../api/types";
import { KNOWN_KINDS } from "./Brick";
import { Greek, RichText } from "./Greek";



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

/** Pieces of a form in their colours, each with its name for a screen reader and on hover. */
function Pieces({ pieces }: { pieces: BlockView[] | null }) {
  return (pieces ?? []).map((piece, index) => (
    <span
      key={index}
      className={`formation__piece brick--${KNOWN_KINDS.has(piece.kind) ? piece.kind : "plain"}`}
      title={piece.label}
      data-kind={piece.kind}
    >
      <Greek>{piece.text}</Greek>
      <span className="sr-only"> ({piece.label})</span>
    </span>
  ));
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
                  <Pieces pieces={row.pieces} />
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

/**
 * A table of gender, case and number: a participle's forms or the article
 * (ADR 0019). As above, every Greek string comes from the server. A form not
 * yet taught, or that the course does not have, is a dash.
 */
export function NominalTable({
  table,
  renderForm,
}: {
  table: NominalTableData;
  /** How a form is shown; the verb page makes it a button. */
  renderForm?: (cell: NominalCell) => ReactNode;
}) {
  const groups = table.groups ?? [];
  const genders = table.genders ?? [];
  const forms = groups.flatMap((group) => (group.rows ?? []).flatMap((row) => row.cells ?? [])).filter((cell) => cell.surface);
  const fresh = forms.filter((cell) => cell.new).length;
  const mixed = fresh > 0 && fresh < forms.length;
  const unattested = forms.some((cell) => !cell.attested);
  return (
    <figure className="formation nominal">
      <div
        className="table-scroll"
        tabIndex={0}
        role="group"
        aria-label={`${table.title}: the forms (scrolls sideways on small screens)`}
        data-testid="nominal-table"
      >
        <table className="paradigm__table formation__table nominal__table">
          <caption>
            <RichText text={table.title} />
          </caption>
          <thead>
            <tr>
              <th scope="col">Case</th>
              {genders.map((gender) => (
                <th key={gender} scope="col" className="nominal__gender">
                  {gender}
                </th>
              ))}
            </tr>
          </thead>
          {groups.map((group) => (
            <tbody key={group.number} data-number={group.number}>
              <tr>
                <th scope="rowgroup" colSpan={genders.length + 1} className="nominal__number">
                  {group.number}
                </th>
              </tr>
              {(group.rows ?? []).map((row) => (
                <tr key={row.case}>
                  <th scope="row">{row.case}</th>
                  {(row.cells ?? []).map((cell) => {
                    const marked = mixed && cell.new;
                    return (
                      <td
                        key={cell.gender}
                        className={marked ? "nominal__cell nominal__cell--new" : "nominal__cell"}
                        data-form-id={cell.formId}
                        data-new={cell.new ? "true" : "false"}
                      >
                        {cell.surface ? (
                          <>
                            <span className="nominal__form">
                              {renderForm ? renderForm(cell) : <Greek>{cell.surface}</Greek>}
                              {cell.attested ? null : (
                                <>
                                  <sup aria-hidden="true">*</sup>
                                  <span className="sr-only"> (regular form, not in the New Testament)</span>
                                </>
                              )}
                            </span>
                            {!renderForm && (cell.pieces ?? []).length > 0 ? (
                              <span className="nominal__pieces">
                                <Pieces pieces={cell.pieces} />
                              </span>
                            ) : null}
                            {marked ? <span className="formation__new nominal__new">new</span> : null}
                          </>
                        ) : (
                          <>
                            <span aria-hidden="true">–</span>
                            <span className="sr-only">not shown</span>
                          </>
                        )}
                      </td>
                    );
                  })}
                </tr>
              ))}
            </tbody>
          ))}
        </table>
      </div>
      {mixed || unattested ? (
        <figcaption className="formation__note">
          {mixed ? "The forms marked “new” are the ones this step adds. " : null}
          {unattested ? "* A regular form that does not itself occur in the New Testament." : null}
        </figcaption>
      ) : null}
    </figure>
  );
}
