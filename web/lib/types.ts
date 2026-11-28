export type Intensity = "strict" | "balanced" | "stretch";

export interface Contact { fullName: string; location: string; phone: string; email: string; linkedIn: string; portfolio: string }
export interface SkillGroup { name: string; items: string[] }
export interface Experience { company: string; title: string; location: string; start: string; end: string; bullets: string[] }
export interface Project { name: string; stack: string[]; bullets: string[] }
export interface Education { degree: string; school: string; location: string; end: string; gpa: string; notes: string[] }
export interface Profile {
  contact: Contact; headline: string; summary: string; skills: SkillGroup[]; experience: Experience[];
  projects: Project[]; education: Education[]; additional: string[]; factBank: string[];
}
export interface Synonym { jobTerm: string; profileSkill: string }
export interface HonestyRules {
  bannedPhrases: string[]; skillConfidence: Record<string, "production" | "used" | "familiar">;
  contextFacts: string[]; synonyms: Synonym[]; pageLimit: number;
}
export type FitLevel = "strong" | "good" | "stretch" | "long_shot";
export interface FitVerdict { level: FitLevel; reason: string; met: string[]; partial: string[]; missing: string[]; requiredMet: number; requiredTotal: number }
export interface Coverage { matched: string[]; missing: string[]; total: number }
export interface Violation { section: string; line: string; reason: string }
export interface TailoringResult {
  id: number; resume: Profile; fit: FitVerdict; coverage: Coverage; violations: Violation[]; synonyms: Synonym[] | null; pages: number;
}
export interface TailoringSummary { id: number; company: string; title: string; intensity: Intensity; fitLevel: FitLevel; matched: number; total: number; blocked?: boolean; createdAt: string }
export interface TailoringDetail extends TailoringResult { company: string; title: string; jobDescription: string; intensity: Intensity; createdAt: string }
export interface CreateTailoring { company: string; title: string; jobDescription: string; intensity: Intensity }

export interface CheckupOption { label: string; hint: string }
export interface CheckupQuestion { id: string; topic: string; text: string; quote: string; multi: boolean; options: CheckupOption[] }
export interface CheckupAnswer { question: string; chosen: string[]; other: string }
