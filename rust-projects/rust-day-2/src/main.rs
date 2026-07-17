fn main() {
    let crab = '🦀';
    print!("yummie crabs! {}", crab);
    print!("{}", crab);
    print!("{}", crab);
    print!("{}", crab);
    print!("{}", crab);
    println!();

    let test1 = 9u8;
    let test2 =10u32;
    let sum = test1 as u32 + test2;
    println!("{}", sum);
    let s = swap(6u32, 7u32);
    println!("{} {}", s.0, s.1);
}

fn swap(x :u32, y :u32) ->(u32, u32) {
   return (y, x);
}
