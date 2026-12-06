import type { TestReportDescriptionVideoAndFourPhotoGridLayoutTestDefinition } from '~/types/testReportDescriptionVideoAndFourPhotoGridLayout'

export type WheelsetTestReportTestId =
  | 'lateral'
  | 'torsional'
  | 'environmental'
  | 'balance'
  | 'fatigue'
  | 'braking'

export interface WheelsetTestReportTestDefinition extends TestReportDescriptionVideoAndFourPhotoGridLayoutTestDefinition {
  id: WheelsetTestReportTestId
  sectionId: `wheelset-${WheelsetTestReportTestId}-test`
}

export const wheelsetTestReportTestDefinitions: readonly WheelsetTestReportTestDefinition[] = [
  {
    id: 'lateral',
    sectionId: 'wheelset-lateral-test',
    hasStandard: true,
    methodCount: 3,
    criteriaCount: 3,
  },
  {
    id: 'torsional',
    sectionId: 'wheelset-torsional-test',
    hasStandard: true,
    methodCount: 4,
    criteriaCount: 3,
  },
  {
    id: 'environmental',
    sectionId: 'wheelset-environmental-test',
    hasStandard: true,
    methodCount: 5,
    criteriaCount: 4,
  },
  {
    id: 'balance',
    sectionId: 'wheelset-balance-test',
    hasStandard: true,
    methodCount: 4,
    criteriaCount: 4,
  },
  {
    id: 'fatigue',
    sectionId: 'wheelset-fatigue-test',
    hasStandard: true,
    methodCount: 4,
    criteriaCount: 3,
  },
  {
    id: 'braking',
    sectionId: 'wheelset-braking-test',
    hasStandard: true,
    methodCount: 5,
    criteriaCount: 4,
  },
]

export function getWheelsetTestReportTestDefinition(
  wheelsetTestReportTestId: WheelsetTestReportTestId,
): WheelsetTestReportTestDefinition {
  const testDefinition = wheelsetTestReportTestDefinitions.find(
    definition => definition.id === wheelsetTestReportTestId,
  )
  if (!testDefinition) {
    throw new Error(`Wheelset test report definition is missing: ${wheelsetTestReportTestId}`)
  }
  return testDefinition
}
