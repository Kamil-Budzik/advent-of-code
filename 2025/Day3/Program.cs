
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
