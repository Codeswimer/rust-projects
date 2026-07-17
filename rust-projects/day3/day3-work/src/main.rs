fn main() {
   let e = empty();
   println!("{:?}", e);

   let x = 41u8;
   if x >= 45u8{
    println!("it is up to 42")
   }
   else {
    println!("less than 42")
   }

}

fn empty() ->() {
    ()
}
