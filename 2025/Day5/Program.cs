
var availableRanges = new List<(long first, long second)>();
var ids = new List<string>();
var reachedEmpty = false;
var total = 0;

foreach (var line in File.ReadLines("./day5.txt"))
{
    if (string.IsNullOrEmpty(line))
    {
        reachedEmpty = true;
        continue;
    }

    if (!reachedEmpty)
    {
        var nums = line.Split("-");
        var first = long.Parse(nums[0]);
        var second = long.Parse(nums[1]);
        availableRanges.Add((first, second));
    }
    else
    {
        var id = long.Parse(line);
        var isFresh = availableRanges.Any(r => id >= r.first && id <= r.second);

        if (isFresh)
        {
            total++;
        }

    }
}


Console.WriteLine("Part 1 Answer: " + total);
