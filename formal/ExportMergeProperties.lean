import MergeProofs
open Lean Meta Elab Command

/-! Export a deliberately small, checked-by-shape expression language from the
elaborated theorem types. No theorem-specific assertions are reconstructed.
Unsupported terms and binder types fail the export rather than being ignored. -/

private def node (op : String) (args : Array Json := #[]) : Json :=
  Json.mkObj [("op", toJson op), ("args", Json.arr args)]

private partial def encodeExpr (e : Expr) : MetaM Json := do
  if e.isFVar then
    let decl ← e.fvarId!.getDecl
    return Json.mkObj [("op", toJson "var"), ("name", toJson decl.userName.toString)]
  let head := e.getAppFn
  let args := e.getAppArgs
  if head.isConstOf ``merge && args.size == 2 then
    return node "merge" (← args.mapM encodeExpr)
  if head.isConstOf ``SemEq && args.size == 2 then
    return node "semanticEquality" (← args.mapM encodeExpr)
  if head.isConstOf ``WellFormedJson && args.size == 1 then
    return node "wellFormed" (← args.mapM encodeExpr)
  if head.isConstOf ``Json.obj && args.size == 1 then
    return node "object" (← args.mapM encodeExpr)
  -- RBNode.leaf has implicit key and value type arguments.
  if head.isConstOf ``RBNode.leaf && args.size == 2 then
    return node "emptyFields"
  throwError "Unsupported property expression: {e}"

private def exportProperty (name : Name) : MetaM Json := do
  let info ← getConstInfo name
  forallTelescope info.type fun xs conclusion => do
    let mut parameters : Array Json := #[]
    let mut premises : Array Json := #[]
    for x in xs do
      let decl ← x.fvarId!.getDecl
      let ty := decl.type
      if (← isDefEq ty (mkConst ``Json)) then
        parameters := parameters.push (Json.mkObj [
          ("name", toJson decl.userName.toString), ("type", toJson "Json")])
      else if (← isDefEq ty (mkConst ``Fields)) then
        parameters := parameters.push (Json.mkObj [
          ("name", toJson decl.userName.toString), ("type", toJson "Fields")])
      else if (← isProp ty) then
        premises := premises.push (← encodeExpr ty)
      else
        throwError "Unsupported binder in {name}: {ty}"
    return Json.mkObj [
      ("theorem", toJson name.toString), ("parameters", Json.arr parameters),
      ("premises", Json.arr premises), ("conclusion", ← encodeExpr conclusion)]

run_cmd do
  let properties ← liftTermElabM do
    goPropertyTheorems.toArray.mapM fun name => do
      let property ← exportProperty name
      pure property
  liftIO (IO.println (Json.arr properties).compress)
