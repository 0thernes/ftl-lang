;; Upstream levenshtein-distance from bddicken/languages common-lisp/code.lisp
;; at 48fce55, wrapped in the current file/checksum harness.
;; Compile with (speed 3) (safety 0).
(declaim (optimize (speed 3) (safety 0) (debug 0)))

(defun levenshtein-distance (s1 s2)
  (declare (type simple-string s1 s2) (values fixnum))
  (cond ((string= s1 s2) 0)
        ((zerop (length s1)) (length s2))
        ((zerop (length s2)) (length s1))
        (t
         (when (> (length s1) (length s2)) (rotatef s1 s2))
         (let* ((m (length s1))
                (n (length s2))
                (prev-row (make-array (1+ m) :element-type 'fixnum))
                (curr-row (make-array (1+ m) :element-type 'fixnum)))
           (declare (type fixnum m n)
                    (type (simple-array fixnum (*)) prev-row curr-row))
           (loop for i from 0 to m do (setf (aref prev-row i) i))
           (loop for j from 1 to n do
                 (setf (aref curr-row 0) j)
                 (loop for i from 1 to m do
                       (let ((cost (if (char= (char s1 (1- i)) (char s2 (1- j))) 0 1)))
                         (declare (type fixnum cost))
                         (setf (aref curr-row i)
                               (min (1+ (aref prev-row i))
                                    (1+ (aref curr-row (1- i)))
                                    (+ (aref prev-row (1- i)) cost)))))
                 (replace prev-row curr-row))
           (aref prev-row m)))))

(defun read-words (path)
  (let ((acc '()))
    (with-open-file (in path)
      (loop for line = (read-line in nil nil)
            while line
            for trimmed = (string-trim '(#\Return) line)
            when (plusp (length trimmed))
              do (push (coerce trimmed 'simple-string) acc)))
    (coerce (nreverse acc) 'vector)))

(defun all-dist (words)
  (let ((n (length words)) (sum 0))
    (declare (fixnum n sum))
    (loop for i from 0 below n do
          (loop for j from (1+ i) below n do
                (incf sum (levenshtein-distance (aref words i) (aref words j)))))
    sum))

(defun now-ns ()
  (let ((units internal-time-units-per-second))
    (values (floor (* (get-internal-real-time) (/ 1000000000 units))))))

(defun main ()
  (let* ((args (rest sb-ext:*posix-argv*))
         (run-ms (parse-integer (first args)))
         (warmup (parse-integer (second args)))
         (words (read-words (third args))))
    (let ((budget (* warmup 1000000)) (total 0))
      (loop while (< total budget) do
            (let ((t0 (now-ns)))
              (all-dist words)
              (incf total (- (now-ns) t0)))))
    (let* ((budget (* run-ms 1000000))
           (total 0)
           (samples '())
           (last 0))
      (loop while (< total budget) do
            (let* ((t0 (now-ns))
                   (s (all-dist words))
                   (dt (- (now-ns) t0)))
              (incf total dt)
              (push dt samples)
              (setf last s)))
      (let* ((n (length samples))
             (mss (mapcar (lambda (x) (/ x 1000000.0d0)) samples))
             (sum (reduce #'+ mss))
             (mean (/ sum n))
             (mn (reduce #'min mss))
             (mx (reduce #'max mss))
             (ss (reduce #'+ (mapcar (lambda (x) (expt (- x mean) 2)) mss))))
        (format t "~,6f,~,6f,~,6f,~,6f,~d,~d~%"
                mean (sqrt (/ ss n)) mn mx n last)))))

(main)
