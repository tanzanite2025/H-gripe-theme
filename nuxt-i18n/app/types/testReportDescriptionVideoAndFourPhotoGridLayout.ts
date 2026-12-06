export interface TestReportDescriptionVideoAndFourPhotoGridLayoutMediaConfiguration {
  videoSourcePath: string | null
  videoPosterPath: string | null
  photoSourcePaths: readonly [string | null, string | null, string | null, string | null]
}

export interface TestReportDescriptionVideoAndFourPhotoGridLayoutTestDefinition {
  id: string
  sectionId: string
  hasStandard: boolean
  methodCount: number
  criteriaCount: number
  mediaConfiguration?: TestReportDescriptionVideoAndFourPhotoGridLayoutMediaConfiguration
}
