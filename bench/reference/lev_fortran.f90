! Faithful to bddicken/languages levenshtein/fortran/levenshtein.f90 at 48fce55:
! two rows, shorter string on the columns, row reuse by array assignment (a copy).
program lev
  implicit none
  integer :: run_ms, warmup_ms, nw, i, j, ios, nrun
  integer(8) :: t0, t1, rate, budget, total, last, dt
  integer(8), allocatable :: samples(:)
  character(len=512) :: path
  character(len=1024), allocatable :: words(:)
  character(len=8192) :: line
  real(8) :: mean, std, mn, mx, sum, ss

  call get_command_argument(1, line); read(line, *) run_ms
  call get_command_argument(2, line); read(line, *) warmup_ms
  call get_command_argument(3, path)
  nw = 0
  open(10, file=trim(path), status='old')
  do
    read(10, '(A)', iostat=ios) line
    if (ios /= 0) exit
    if (len_trim(line) > 0) nw = nw + 1
  end do
  rewind(10)
  allocate(words(nw))
  i = 0
  do
    read(10, '(A)', iostat=ios) line
    if (ios /= 0) exit
    if (len_trim(line) > 0) then
      i = i + 1
      words(i) = trim(line)
    end if
  end do
  close(10)

  call system_clock(count_rate=rate)
  budget = int(warmup_ms, 8) * rate / 1000
  total = 0
  do while (total < budget)
    call system_clock(t0)
    last = all_dist(words, nw)
    call system_clock(t1)
    total = total + (t1 - t0)
  end do
  budget = int(run_ms, 8) * rate / 1000
  total = 0
  nrun = 0
  allocate(samples(10000))
  do while (total < budget .and. nrun < 10000)
    call system_clock(t0)
    last = all_dist(words, nw)
    call system_clock(t1)
    dt = t1 - t0
    total = total + dt
    nrun = nrun + 1
    samples(nrun) = dt
  end do
  sum = 0
  mn = samples(1) * 1000.0d0 / rate
  mx = mn
  do i = 1, nrun
    mean = samples(i) * 1000.0d0 / rate
    sum = sum + mean
    if (mean < mn) mn = mean
    if (mean > mx) mx = mean
  end do
  mean = sum / nrun
  ss = 0
  do i = 1, nrun
    std = samples(i) * 1000.0d0 / rate - mean
    ss = ss + std * std
  end do
  std = sqrt(ss / nrun)
  write(*, '(F0.6,",",F0.6,",",F0.6,",",F0.6,",",I0,",",I0)') mean, std, mn, mx, nrun, last

contains
  integer(8) function all_dist(words, n)
    character(len=*), intent(in) :: words(:)
    integer, intent(in) :: n
    integer :: i, j
    all_dist = 0
    do i = 1, n
      do j = i + 1, n
        all_dist = all_dist + levd(words(i), words(j))
      end do
    end do
  end function

  integer function levd(s1, s2)
    character(len=*), intent(in) :: s1, s2
    integer :: m, n, i, j, cost
    integer, allocatable :: prev(:), curr(:)
    character(len=:), allocatable :: a, b
    if (len_trim(s1) > len_trim(s2)) then
      a = trim(s2); b = trim(s1)
    else
      a = trim(s1); b = trim(s2)
    end if
    m = len(a); n = len(b)
    allocate(prev(0:m), curr(0:m))
    do i = 0, m
      prev(i) = i
    end do
    do j = 1, n
      curr(0) = j
      do i = 1, m
        if (a(i:i) == b(j:j)) then
          cost = 0
        else
          cost = 1
        end if
        curr(i) = min(prev(i) + 1, curr(i - 1) + 1, prev(i - 1) + cost)
      end do
      prev = curr
    end do
    levd = prev(m)
  end function
end program
