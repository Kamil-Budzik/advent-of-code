// PART 1
var total = 0;

foreach (var bank in File.ReadLines("./day3.txt"))
{
    int largestJoltage = 0;

    for (var i = 0; i < bank.Length; i++)
    {
        char curr = bank[i];
        for (var j = i + 1; j < bank.Length; j++)
        {
            var currJoltage = Int32.Parse($"{curr}{bank[j]}");
            largestJoltage = Math.Max(currJoltage, largestJoltage);
        }
    }
    Console.WriteLine(bank + " gives us " + largestJoltage);
    total += largestJoltage;
}

Console.WriteLine(total);

// PART 2 - I couldnt finish it unfortunately
// var total = 0;
//
// foreach (var bank in File.ReadLines("./day3.test.txt"))
// {
//     string largestJoltage = "";
//     int bankLength = bank.Length;
//     int joltageLength = 12;
//
//     int startPos = 0;
//     int index = 0;
//     for (var i = 0; i < joltageLength; i++)
//     {
//         Console.WriteLine($"Mamy index {i} ");
//         int biggestNumberFromTheLeft = 0;
//
//
//
//         for (var j = startPos; j < bank.Length; j++)
//         {
//             Console.WriteLine($"Mamy j {j} ");
//             int remainingNumbers = bankLength - j - 1;
//
//             if (joltageLength - i - 1 > remainingNumbers)
//             {
//
//                 Console.WriteLine($"klimamy continue, curr number {largestJoltage} remainNumbers {remainingNumbers} ");
//                 continue;
//             }
//
//
//             Console.WriteLine($"Ustawiamy max z biggest {biggestNumberFromTheLeft} oraz z current j {bank[j]}");
//             if (bank[j] > biggestNumberFromTheLeft)
//             {
//                 biggestNumberFromTheLeft = bank[j];
//                 index = j;
//             }
//             remainingNumbers--;
//
//         }
//
//         startPos = index + 1;
//         largestJoltage += biggestNumberFromTheLeft.ToString();
//         Console.WriteLine("");
//
//     }
//
//     Console.WriteLine(bank + " dostalismy ", largestJoltage);
// }
//
// Console.WriteLine(total);
