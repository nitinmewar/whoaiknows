// Its own module so the landing and the public result page can name a market
// without pulling the account screens into their bundle.

// The markets a customer can pick. Deliberately a short list of places people
// actually ask us about rather than every ISO code: a wrong code is a whole
// run asked in the wrong country.
export const COUNTRIES: [string, string][] = [
  ['US', 'United States'], ['GB', 'United Kingdom'], ['IN', 'India'], ['CA', 'Canada'],
  ['AU', 'Australia'], ['DE', 'Germany'], ['FR', 'France'], ['ES', 'Spain'], ['IT', 'Italy'],
  ['NL', 'Netherlands'], ['SE', 'Sweden'], ['PL', 'Poland'], ['BR', 'Brazil'], ['MX', 'Mexico'],
  ['AR', 'Argentina'], ['JP', 'Japan'], ['KR', 'South Korea'], ['CN', 'China'], ['SG', 'Singapore'],
  ['ID', 'Indonesia'], ['AE', 'United Arab Emirates'], ['SA', 'Saudi Arabia'], ['ZA', 'South Africa'],
  ['NG', 'Nigeria'], ['IL', 'Israel'], ['TR', 'Turkey'],
]
export const LANGUAGES: [string, string][] = [
  ['en', 'English'], ['hi', 'Hindi'], ['es', 'Spanish'], ['pt', 'Portuguese'], ['fr', 'French'],
  ['de', 'German'], ['it', 'Italian'], ['nl', 'Dutch'], ['sv', 'Swedish'], ['pl', 'Polish'],
  ['ja', 'Japanese'], ['ko', 'Korean'], ['zh', 'Chinese'], ['ar', 'Arabic'], ['id', 'Indonesian'],
  ['he', 'Hebrew'], ['tr', 'Turkish'],
]

// marketName is the name a list gives a code, or the code itself.
export const marketName = (list: [string, string][], code: string) =>
  list.find(([c]) => c === code)?.[1] ?? code
