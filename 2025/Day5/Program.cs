
// PART 1:
// var availableRanges = new List<(long first, long second)>();
// var ids = new List<string>();
// var reachedEmpty = false;
// var total = 0;
//
// foreach (var line in File.ReadLines("./day5.txt"))
// {
//     if (string.IsNullOrEmpty(line))
//     {
//         reachedEmpty = true;
//         continue;
//     }
//
//     if (!reachedEmpty)
//     {
//         var nums = line.Split("-");
//         var first = long.Parse(nums[0]);
//         var second = long.Parse(nums[1]);
//         availableRanges.Add((first, second));
//     }
//     else
//     {
//         var id = long.Parse(line);
//         var isFresh = availableRanges.Any(r => id >= r.first && id <= r.second);
//
//         if (isFresh)
//         {
//             total++;
//         }
//
//     }
// }
//
//
// Console.WriteLine("Part 1 Answer: " + total);


// PART 2
var ranges = new List<(long first, long second)>();

foreach (var line in File.ReadLines("./day5.txt"))
{
    // Second part of this file is irrelevant, divided by blank line
    if (string.IsNullOrEmpty(line))
    {
        break;
    }

    {
        var nums = line.Split("-");
        var first = long.Parse(nums[0]);
        var second = long.Parse(nums[1]);
        ranges.Add((first, second));
    }
}

ranges.Sort((a, b) => a.first.CompareTo(b.first));


var availableRanges = new List<(long first, long second)>();
long currentFirst = ranges[0].first;
long currentSecond = ranges[0].second;


foreach (var r in ranges)
{

    if (r.first <= currentSecond)
    {
        if (r.second > currentSecond)
        {
            currentSecond = r.second;
        }

    }
    else
    {
        availableRanges.Add((currentFirst, currentSecond));
        currentFirst = r.first;
        currentSecond = r.second;

    }
}
// Loop ends before the last element, so adding it manually
availableRanges.Add((currentFirst, currentSecond));


long total = 0;

foreach (var range in availableRanges)
{
    total += range.second - range.first + 1;
}


Console.WriteLine("Part 2 answer " + total);
