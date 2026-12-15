<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * The figures of the email messages sent to one Mailbox provider's domains (ADR 0185), each ratebeside its denominator as a (numerator, denominator, rate) triple, with no volume floor: a smallrow reads as small. Display only: no limit reads a row. The provider is read when the figuresare read, from where the recipient domain's mail goes, so a domain not yet looked up is in therow of its own until it is.
*/
class MailboxProviderFigures implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new MailboxProviderFigures and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return MailboxProviderFigures
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): MailboxProviderFigures {
        return new MailboxProviderFigures();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the bounced property value. Messages the provider reported bounced, hard, soft or a Sender rejection, over the messages sent
     * @return RateTriple|null
    */
    public function getBounced(): ?RateTriple {
        $val = $this->getBackingStore()->get('bounced');
        if (is_null($val) || $val instanceof RateTriple) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'bounced'");
    }

    /**
     * Gets the clicked property value. Tracked messages a person clicked, over the tracked messages sent (ADR 0120), as the click rate counts them
     * @return RateTriple|null
    */
    public function getClicked(): ?RateTriple {
        $val = $this->getBackingStore()->get('clicked');
        if (is_null($val) || $val instanceof RateTriple) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'clicked'");
    }

    /**
     * Gets the complainedCount property value. Messages a recipient complained about, whatever the provider
     * @return int|null
    */
    public function getComplainedCount(): ?int {
        $val = $this->getBackingStore()->get('complainedCount');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'complainedCount'");
    }

    /**
     * Gets the complaintRate property value. Complaints over delivered messages; null on the row of a provider that reports no complaints (only Microsoft's consumer mail and the Yahoo family do), and on the row of the domains not yet looked up, never 0
     * @return RateTriple|null
    */
    public function getComplaintRate(): ?RateTriple {
        $val = $this->getBackingStore()->get('complaintRate');
        if (is_null($val) || $val instanceof RateTriple) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'complaintRate'");
    }

    /**
     * Gets the delivered property value. Messages the provider reported delivered over the messages sent
     * @return RateTriple|null
    */
    public function getDelivered(): ?RateTriple {
        $val = $this->getBackingStore()->get('delivered');
        if (is_null($val) || $val instanceof RateTriple) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'delivered'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'bounced' => fn(ParseNode $n) => $o->setBounced($n->getObjectValue([RateTriple::class, 'createFromDiscriminatorValue'])),
            'clicked' => fn(ParseNode $n) => $o->setClicked($n->getObjectValue([RateTriple::class, 'createFromDiscriminatorValue'])),
            'complainedCount' => fn(ParseNode $n) => $o->setComplainedCount($n->getIntegerValue()),
            'complaintRate' => fn(ParseNode $n) => $o->setComplaintRate($n->getObjectValue([RateTriple::class, 'createFromDiscriminatorValue'])),
            'delivered' => fn(ParseNode $n) => $o->setDelivered($n->getObjectValue([RateTriple::class, 'createFromDiscriminatorValue'])),
            'provider' => fn(ParseNode $n) => $o->setProvider($n->getEnumValue(MailboxProvider::class)),
            'unconfirmedCount' => fn(ParseNode $n) => $o->setUnconfirmedCount($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the provider property value. The Mailbox provider; null on the row of the domains not yet looked up (and of the messages whose address an Erasure cleared)
     * @return MailboxProvider|null
    */
    public function getProvider(): ?MailboxProvider {
        $val = $this->getBackingStore()->get('provider');
        if (is_null($val) || $val instanceof MailboxProvider) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'provider'");
    }

    /**
     * Gets the unconfirmedCount property value. Messages handed to the provider whose answer never came (ADR 0245), beside the ones sent: in no rate, as no delivery or bounce of them is known
     * @return int|null
    */
    public function getUnconfirmedCount(): ?int {
        $val = $this->getBackingStore()->get('unconfirmedCount');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unconfirmedCount'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('bounced', $this->getBounced());
        $writer->writeObjectValue('clicked', $this->getClicked());
        $writer->writeIntegerValue('complainedCount', $this->getComplainedCount());
        $writer->writeObjectValue('complaintRate', $this->getComplaintRate());
        $writer->writeObjectValue('delivered', $this->getDelivered());
        $writer->writeEnumValue('provider', $this->getProvider());
        $writer->writeIntegerValue('unconfirmedCount', $this->getUnconfirmedCount());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the bounced property value. Messages the provider reported bounced, hard, soft or a Sender rejection, over the messages sent
     * @param RateTriple|null $value Value to set for the bounced property.
    */
    public function setBounced(?RateTriple $value): void {
        $this->getBackingStore()->set('bounced', $value);
    }

    /**
     * Sets the clicked property value. Tracked messages a person clicked, over the tracked messages sent (ADR 0120), as the click rate counts them
     * @param RateTriple|null $value Value to set for the clicked property.
    */
    public function setClicked(?RateTriple $value): void {
        $this->getBackingStore()->set('clicked', $value);
    }

    /**
     * Sets the complainedCount property value. Messages a recipient complained about, whatever the provider
     * @param int|null $value Value to set for the complainedCount property.
    */
    public function setComplainedCount(?int $value): void {
        $this->getBackingStore()->set('complainedCount', $value);
    }

    /**
     * Sets the complaintRate property value. Complaints over delivered messages; null on the row of a provider that reports no complaints (only Microsoft's consumer mail and the Yahoo family do), and on the row of the domains not yet looked up, never 0
     * @param RateTriple|null $value Value to set for the complaintRate property.
    */
    public function setComplaintRate(?RateTriple $value): void {
        $this->getBackingStore()->set('complaintRate', $value);
    }

    /**
     * Sets the delivered property value. Messages the provider reported delivered over the messages sent
     * @param RateTriple|null $value Value to set for the delivered property.
    */
    public function setDelivered(?RateTriple $value): void {
        $this->getBackingStore()->set('delivered', $value);
    }

    /**
     * Sets the provider property value. The Mailbox provider; null on the row of the domains not yet looked up (and of the messages whose address an Erasure cleared)
     * @param MailboxProvider|null $value Value to set for the provider property.
    */
    public function setProvider(?MailboxProvider $value): void {
        $this->getBackingStore()->set('provider', $value);
    }

    /**
     * Sets the unconfirmedCount property value. Messages handed to the provider whose answer never came (ADR 0245), beside the ones sent: in no rate, as no delivery or bounce of them is known
     * @param int|null $value Value to set for the unconfirmedCount property.
    */
    public function setUnconfirmedCount(?int $value): void {
        $this->getBackingStore()->set('unconfirmedCount', $value);
    }

}
