installAnsible () {
  sudo apt-get update 
  sleep 150
  sudo apt install software-properties-common -y
  sudo apt-add-repository ppa:ansible/ansible
  sudo apt-get update -y
  sudo apt-get install ansible -y
  sudo apt-get -y purge cloud-init
  sleep 20
  ansible-galaxy collection install community.general
}

installAnsible
