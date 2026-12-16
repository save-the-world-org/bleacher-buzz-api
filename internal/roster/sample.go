package roster

// Sample is the team a new volume starts with (store.SeedRoster), so a new
// environment shows a whole roster before a coach saves the real one. Every
// person, team, league, field and address in it is invented, as everything in
// this public repository is: example.com addresses and (555) 010-01xx numbers,
// the range kept for fiction. A coach's first save replaces it.
//
// Allergies are short food names on purpose: every family reads them, without
// the child's name, on the snack sheet (the server's safetyNotes). Where an
// EpiPen is, or how a condition is handled, is a medical note, which only a
// coach or an admin sees.
func Sample() Roster {
	return Roster{
		Team: Team{
			League:   "Buzzfield Rec League",
			Sport:    "Soccer",
			Season:   "Spring 2027",
			Name:     "Green Rockets",
			Division: "U8 Coed",
			Schedule: "Saturdays, 9:00 AM",
			Venue:    "Buzzfield Park, Field 1, 100 Example Way",
			Coaches: []Coach{
				{Name: "Dana Rivers", Phone: "(555) 010-0101", Email: "dana.rivers@example.com"},
				{Name: "Sam Okafor", Phone: "(555) 010-0102", Email: "sam.okafor@example.com"},
			},
		},
		Players: []Player{
			{Name: "Ava Brightwater", Number: 3, Avatar: "🦊", UniformSize: "Youth Small",
				GuardianEmail:     "brightwater.family@example.com",
				EmergencyContact:  &Contact{Name: "Morgan Brightwater", Cell: "(555) 010-0111"},
				Allergies:         "Peanuts and tree nuts",
				MedicalConditions: "EpiPen in the blue team bag, front pocket"},
			{Name: "Leo Fairbanks", Number: 7, Avatar: "🦁", UniformSize: "Youth Medium",
				GuardianEmail:     "fairbanks.home@example.com",
				EmergencyContact:  &Contact{Name: "Jamie Fairbanks", Home: "(555) 010-0112", Cell: "(555) 010-0113"},
				MedicalConditions: "Asthma: inhaler in his backpack before warm-ups"},
			{Name: "Mila Okonkwo", Number: 9, Avatar: "🦄", UniformSize: "Youth Small",
				GuardianEmail:    "okonkwo.parents@example.com",
				EmergencyContact: &Contact{Name: "Ada Okonkwo", Cell: "(555) 010-0114"}},
			{Name: "Theo Marchetti", Number: 11, Avatar: "🦖", UniformSize: "Youth Medium",
				GuardianEmail:    "marchetti.crew@example.com",
				EmergencyContact: &Contact{Name: "Luca Marchetti", Cell: "(555) 010-0115"},
				Allergies:        "Dairy"},
			{Name: "Zara Lindqvist", Number: 4, Avatar: "🐝", UniformSize: "Youth Small",
				GuardianEmail:    "lindqvist.family@example.com",
				EmergencyContact: &Contact{Name: "Erik Lindqvist", Cell: "(555) 010-0116"}},
			{Name: "Eli Navarro", Number: 5, Avatar: "🐢", UniformSize: "Youth Medium",
				GuardianEmail:     "navarro.home@example.com",
				EmergencyContact:  &Contact{Name: "Rosa Navarro", Home: "(555) 010-0117", Cell: "(555) 010-0118"},
				MedicalConditions: "Wears glasses: sports goggles for games"},
			{Name: "Nora Castellanos", Number: 8, Avatar: "🦋", UniformSize: "Youth Small",
				GuardianEmail:    "castellanos.family@example.com",
				EmergencyContact: &Contact{Name: "Diego Castellanos", Cell: "(555) 010-0119"}},
			{Name: "Finn O'Malley", Number: 10, Avatar: "🦈", UniformSize: "Youth Medium",
				GuardianEmail:    "omalley.home@example.com",
				EmergencyContact: &Contact{Name: "Siobhan O'Malley", Cell: "(555) 010-0120"},
				Allergies:        "Strawberries"},
			{Name: "Ruby Haddad", Number: 2, Avatar: "🐼", UniformSize: "Youth Small",
				GuardianEmail:    "haddad.family@example.com",
				EmergencyContact: &Contact{Name: "Omar Haddad", Cell: "(555) 010-0121"}},
			{Name: "Max Delacroix", Number: 6, Avatar: "🐯", UniformSize: "Youth Medium",
				GuardianEmail:    "delacroix.home@example.com",
				EmergencyContact: &Contact{Name: "Claire Delacroix", Cell: "(555) 010-0122"}},
		},
	}
}
