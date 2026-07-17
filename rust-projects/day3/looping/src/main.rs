fn main() {
    let mut x = 0u16;
    loop {
        x += 1u16;
        if  x == 42u16{
            break;
        }
    }
    println!("{}", x);
    while x != 42 {
        x += 1u16;
    }
    println!("{}", x);

    for i in 0u8..10u8{
        println!("{}", i)
    }
    println!();
    for j in 0u8..=10u8{
        println!("{}", j)
    }

    let mut b = 14u8;
    match b {
        num1 @  1..10 =>{
            println!("{} is less than 10, greater than 0", num1)
        }
        num2 @ 10..20 => {
            println!("{} is greater than 9, less than 20", num2)
        }
        my_match @ 20u8..100u8=>{
            println!("{} is the number", my_match)
        }
        _ => {
            println!("{} < 20", b)
        }
    }
    b = 7u8;
    println!("{}", b)
}
