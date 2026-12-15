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
 * Complaint and bounce rates of one Sending domain over a trailing window (ADR 0011).Complaint rate is complaints / deliveries, both to the mailbox providers that report complaints(Outlook.com and the Yahoo family, ADR 0185), undefined while those deliveries are under thevolume floor; bounce rate is hard bounces / sent; sender rejection rate is sender rejections / sent.
*/
class SendingDomainRatesResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SendingDomainRatesResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SendingDomainRatesResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SendingDomainRatesResource {
        return new SendingDomainRatesResource();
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
     * Gets the bounceRate property value. Hard bounces over sent
     * @return RateTriple|null
    */
    public function getBounceRate(): ?RateTriple {
        $val = $this->getBackingStore()->get('bounceRate');
        if (is_null($val) || $val instanceof RateTriple) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'bounceRate'");
    }

    /**
     * Gets the complaintCoverage property value. The share of the window's deliveries the Complaint rate counts: its deliveries over everydelivery; the rate is null when nothing was delivered
     * @return RateTriple|null
    */
    public function getComplaintCoverage(): ?RateTriple {
        $val = $this->getBackingStore()->get('complaintCoverage');
        if (is_null($val) || $val instanceof RateTriple) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'complaintCoverage'");
    }

    /**
     * Gets the complaintRate property value. Complaints over deliveries, both to the mailbox providers that report complaints; the rateis null while those deliveries are under the Instance's floor of reporting deliveries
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
     * Gets the domain property value. The domain the rates are for
     * @return string|null
    */
    public function getDomain(): ?string {
        $val = $this->getBackingStore()->get('domain');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'domain'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'bounceRate' => fn(ParseNode $n) => $o->setBounceRate($n->getObjectValue([RateTriple::class, 'createFromDiscriminatorValue'])),
            'complaintCoverage' => fn(ParseNode $n) => $o->setComplaintCoverage($n->getObjectValue([RateTriple::class, 'createFromDiscriminatorValue'])),
            'complaintRate' => fn(ParseNode $n) => $o->setComplaintRate($n->getObjectValue([RateTriple::class, 'createFromDiscriminatorValue'])),
            'domain' => fn(ParseNode $n) => $o->setDomain($n->getStringValue()),
            'senderRejectionRate' => fn(ParseNode $n) => $o->setSenderRejectionRate($n->getObjectValue([RateTriple::class, 'createFromDiscriminatorValue'])),
            'sendingDomainId' => fn(ParseNode $n) => $o->setSendingDomainId($n->getStringValue()),
            'windowDays' => fn(ParseNode $n) => $o->setWindowDays($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the senderRejectionRate property value. Sender rejections over sent, temporary and permanent alike (ADR 0267): mail the receiving siderefused because of the sender or the message, not the address. They are in no bounce rate. Therate is null only when nothing was sent.
     * @return RateTriple|null
    */
    public function getSenderRejectionRate(): ?RateTriple {
        $val = $this->getBackingStore()->get('senderRejectionRate');
        if (is_null($val) || $val instanceof RateTriple) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'senderRejectionRate'");
    }

    /**
     * Gets the sendingDomainId property value. Sending domain id
     * @return string|null
    */
    public function getSendingDomainId(): ?string {
        $val = $this->getBackingStore()->get('sendingDomainId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendingDomainId'");
    }

    /**
     * Gets the windowDays property value. Trailing window the rates cover, in days
     * @return int|null
    */
    public function getWindowDays(): ?int {
        $val = $this->getBackingStore()->get('windowDays');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'windowDays'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('bounceRate', $this->getBounceRate());
        $writer->writeObjectValue('complaintCoverage', $this->getComplaintCoverage());
        $writer->writeObjectValue('complaintRate', $this->getComplaintRate());
        $writer->writeStringValue('domain', $this->getDomain());
        $writer->writeObjectValue('senderRejectionRate', $this->getSenderRejectionRate());
        $writer->writeStringValue('sendingDomainId', $this->getSendingDomainId());
        $writer->writeIntegerValue('windowDays', $this->getWindowDays());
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
     * Sets the bounceRate property value. Hard bounces over sent
     * @param RateTriple|null $value Value to set for the bounceRate property.
    */
    public function setBounceRate(?RateTriple $value): void {
        $this->getBackingStore()->set('bounceRate', $value);
    }

    /**
     * Sets the complaintCoverage property value. The share of the window's deliveries the Complaint rate counts: its deliveries over everydelivery; the rate is null when nothing was delivered
     * @param RateTriple|null $value Value to set for the complaintCoverage property.
    */
    public function setComplaintCoverage(?RateTriple $value): void {
        $this->getBackingStore()->set('complaintCoverage', $value);
    }

    /**
     * Sets the complaintRate property value. Complaints over deliveries, both to the mailbox providers that report complaints; the rateis null while those deliveries are under the Instance's floor of reporting deliveries
     * @param RateTriple|null $value Value to set for the complaintRate property.
    */
    public function setComplaintRate(?RateTriple $value): void {
        $this->getBackingStore()->set('complaintRate', $value);
    }

    /**
     * Sets the domain property value. The domain the rates are for
     * @param string|null $value Value to set for the domain property.
    */
    public function setDomain(?string $value): void {
        $this->getBackingStore()->set('domain', $value);
    }

    /**
     * Sets the senderRejectionRate property value. Sender rejections over sent, temporary and permanent alike (ADR 0267): mail the receiving siderefused because of the sender or the message, not the address. They are in no bounce rate. Therate is null only when nothing was sent.
     * @param RateTriple|null $value Value to set for the senderRejectionRate property.
    */
    public function setSenderRejectionRate(?RateTriple $value): void {
        $this->getBackingStore()->set('senderRejectionRate', $value);
    }

    /**
     * Sets the sendingDomainId property value. Sending domain id
     * @param string|null $value Value to set for the sendingDomainId property.
    */
    public function setSendingDomainId(?string $value): void {
        $this->getBackingStore()->set('sendingDomainId', $value);
    }

    /**
     * Sets the windowDays property value. Trailing window the rates cover, in days
     * @param int|null $value Value to set for the windowDays property.
    */
    public function setWindowDays(?int $value): void {
        $this->getBackingStore()->set('windowDays', $value);
    }

}
