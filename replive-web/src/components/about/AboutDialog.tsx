import {
  Dialog,
  DialogHeader,
  DialogPanel,
  DialogPopup,
  DialogTitle,
} from "@/components/ui/dialog";

interface AboutDialogProps {
  isOpen: boolean;
  onClose: () => void;
}

const Link = ({
  href,
  children,
}: {
  href: string;
  children: React.ReactNode;
}) => (
  <a
    href={href}
    target="_blank"
    rel="noopener noreferrer"
    className="inline-flex items-center gap-1 text-primary underline-offset-4 hover:underline mx-1"
  >
    {children}
  </a>
);

const AboutDialog = ({ isOpen, onClose }: AboutDialogProps) => {
  return (
    <Dialog open={isOpen} onOpenChange={onClose}>
      <DialogPopup>
        <DialogHeader>
          <DialogTitle>このページについて</DialogTitle>
        </DialogHeader>
        <DialogPanel>
          <p>
            このページは
            <Link href="https://github.com/Chilfish/replive-oyu">
              https://github.com/Chilfish/replive-oyu
            </Link>
            をもとに二次開発されたものです。感謝します。
          </p>
        </DialogPanel>
      </DialogPopup>
    </Dialog>
  );
};

export default AboutDialog;
