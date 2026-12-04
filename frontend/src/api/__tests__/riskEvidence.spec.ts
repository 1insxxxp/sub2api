import { resolve } from 'node:path'
import ts from 'typescript'
import { describe, expect, it } from 'vitest'

const supportPath = resolve(process.cwd(), 'src/api/support.ts')
const checkinPath = resolve(process.cwd(), 'src/api/admin/checkinRisk.ts')
const program = ts.createProgram([supportPath, checkinPath], {
  target: ts.ScriptTarget.ES2020,
  module: ts.ModuleKind.ESNext,
  moduleResolution: ts.ModuleResolutionKind.Bundler,
  strictNullChecks: true,
  types: [],
})
const checker = program.getTypeChecker()

function interfaceType(path: string, name: string) {
  const declaration = program.getSourceFile(path)!.statements.find(
    statement => ts.isInterfaceDeclaration(statement) && statement.name.text === name
  )!
  return checker.getTypeAtLocation(declaration)
}

describe('administrator evidence API types', () => {
  it.each([
    [supportPath, 'TrialApplication'],
    [checkinPath, 'RiskReview'],
  ])('accepts an optional nullable shared snapshot in %s %s', (path, name) => {
    const type = interfaceType(path, name)
    const property = type.getProperty('risk_evidence')
    expect(property).toBeDefined()
    expect(property!.flags & ts.SymbolFlags.Optional).toBeTruthy()
    const evidenceType = checker.getTypeOfSymbolAtLocation(property!, property!.valueDeclaration!)
    expect(checker.typeToString(evidenceType)).toBe('RiskReviewEvidence | null | undefined')
  })

  it('excludes evidence and related administrator fields from public support status', () => {
    const type = interfaceType(supportPath, 'SupportStatus')
    const application = type.getProperty('application')!
    const applicationType = checker.getNonNullableType(
      checker.getTypeOfSymbolAtLocation(application, application.valueDeclaration!)
    )
    const names = applicationType.getProperties().map(property => property.name)
    expect(names).toContain('status')
    for (const field of ['risk_evidence', 'risk_reasons', 'related_accounts', 'reviewed_by']) {
      expect(names).not.toContain(field)
    }
  })
})
