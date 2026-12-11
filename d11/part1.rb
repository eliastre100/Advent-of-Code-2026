acc = 2026

File.read(ARGV[0]).split("\n").each do |l|
    eval l
end

puts acc