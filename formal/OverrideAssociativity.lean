-- A minimal model of right-biased override, not the jq++ implementation.
def override (_a b : Nat) : Nat := b

theorem override_assoc (a b c : Nat) :
    override (override a b) c =
    override a (override b c) := by
  rfl

#print axioms override_assoc
