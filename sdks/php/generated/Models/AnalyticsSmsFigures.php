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
 * SMS over some Report days
*/
class AnalyticsSmsFigures implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AnalyticsSmsFigures and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AnalyticsSmsFigures
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AnalyticsSmsFigures {
        return new AnalyticsSmsFigures();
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
     * Gets the cohort property value. The messages a rate is counted over: the Broadcast and Automation messages with Engagement tracking
     * @return AnalyticsClickCohort|null
    */
    public function getCohort(): ?AnalyticsClickCohort {
        $val = $this->getBackingStore()->get('cohort');
        if (is_null($val) || $val instanceof AnalyticsClickCohort) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'cohort'");
    }

    /**
     * Gets the delivered property value. Of the texts sent, those the provider reported delivered
     * @return int|null
    */
    public function getDelivered(): ?int {
        $val = $this->getBackingStore()->get('delivered');
        if (is_null($val) || is_int($val)) {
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
            'cohort' => fn(ParseNode $n) => $o->setCohort($n->getObjectValue([AnalyticsClickCohort::class, 'createFromDiscriminatorValue'])),
            'delivered' => fn(ParseNode $n) => $o->setDelivered($n->getIntegerValue()),
            'from' => fn(ParseNode $n) => $o->setFrom($n->getStringValue()),
            'received' => fn(ParseNode $n) => $o->setReceived($n->getIntegerValue()),
            'sent' => fn(ParseNode $n) => $o->setSent($n->getIntegerValue()),
            'subscribed' => fn(ParseNode $n) => $o->setSubscribed($n->getIntegerValue()),
            'surfaces' => fn(ParseNode $n) => $o->setSurfaces($n->getObjectValue([AnalyticsSurfaces::class, 'createFromDiscriminatorValue'])),
            'to' => fn(ParseNode $n) => $o->setTo($n->getStringValue()),
            'unconfirmed' => fn(ParseNode $n) => $o->setUnconfirmed($n->getIntegerValue()),
            'undelivered' => fn(ParseNode $n) => $o->setUndelivered($n->getIntegerValue()),
            'undeliveredRate' => fn(ParseNode $n) => $o->setUndeliveredRate($n->getFloatValue()),
            'unsubscribed' => fn(ParseNode $n) => $o->setUnsubscribed($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the from property value. The first Report day, `YYYY-MM-DD`
     * @return string|null
    */
    public function getFrom(): ?string {
        $val = $this->getBackingStore()->get('from');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'from'");
    }

    /**
     * Gets the received property value. Texts received from people on those days
     * @return int|null
    */
    public function getReceived(): ?int {
        $val = $this->getBackingStore()->get('received');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'received'");
    }

    /**
     * Gets the sent property value. Messages sent
     * @return int|null
    */
    public function getSent(): ?int {
        $val = $this->getBackingStore()->get('sent');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sent'");
    }

    /**
     * Gets the subscribed property value. Times a person confirmed a subscription to the Channel, or on Telegram started the bot again. A Contact added without a confirmation and a return to email are not counted here, and are in `reachable`.
     * @return int|null
    */
    public function getSubscribed(): ?int {
        $val = $this->getBackingStore()->get('subscribed');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'subscribed'");
    }

    /**
     * Gets the surfaces property value. `sent` by what asked for it
     * @return AnalyticsSurfaces|null
    */
    public function getSurfaces(): ?AnalyticsSurfaces {
        $val = $this->getBackingStore()->get('surfaces');
        if (is_null($val) || $val instanceof AnalyticsSurfaces) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'surfaces'");
    }

    /**
     * Gets the to property value. The last Report day, included
     * @return string|null
    */
    public function getTo(): ?string {
        $val = $this->getBackingStore()->get('to');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'to'");
    }

    /**
     * Gets the unconfirmed property value. Messages handed to the provider whose answer never came: in no other figure, never sent again
     * @return int|null
    */
    public function getUnconfirmed(): ?int {
        $val = $this->getBackingStore()->get('unconfirmed');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unconfirmed'");
    }

    /**
     * Gets the undelivered property value. Of the texts sent, those the provider reported undelivered
     * @return int|null
    */
    public function getUndelivered(): ?int {
        $val = $this->getBackingStore()->get('undelivered');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'undelivered'");
    }

    /**
     * Gets the undeliveredRate property value. Undelivered ÷ sent (0–1)
     * @return float|null
    */
    public function getUndeliveredRate(): ?float {
        $val = $this->getBackingStore()->get('undeliveredRate');
        if (is_null($val) || is_float($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'undeliveredRate'");
    }

    /**
     * Gets the unsubscribed property value. Times a person unsubscribed on the Channel
     * @return int|null
    */
    public function getUnsubscribed(): ?int {
        $val = $this->getBackingStore()->get('unsubscribed');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unsubscribed'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('cohort', $this->getCohort());
        $writer->writeIntegerValue('delivered', $this->getDelivered());
        $writer->writeStringValue('from', $this->getFrom());
        $writer->writeIntegerValue('received', $this->getReceived());
        $writer->writeIntegerValue('sent', $this->getSent());
        $writer->writeIntegerValue('subscribed', $this->getSubscribed());
        $writer->writeObjectValue('surfaces', $this->getSurfaces());
        $writer->writeStringValue('to', $this->getTo());
        $writer->writeIntegerValue('unconfirmed', $this->getUnconfirmed());
        $writer->writeIntegerValue('undelivered', $this->getUndelivered());
        $writer->writeFloatValue('undeliveredRate', $this->getUndeliveredRate());
        $writer->writeIntegerValue('unsubscribed', $this->getUnsubscribed());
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
     * Sets the cohort property value. The messages a rate is counted over: the Broadcast and Automation messages with Engagement tracking
     * @param AnalyticsClickCohort|null $value Value to set for the cohort property.
    */
    public function setCohort(?AnalyticsClickCohort $value): void {
        $this->getBackingStore()->set('cohort', $value);
    }

    /**
     * Sets the delivered property value. Of the texts sent, those the provider reported delivered
     * @param int|null $value Value to set for the delivered property.
    */
    public function setDelivered(?int $value): void {
        $this->getBackingStore()->set('delivered', $value);
    }

    /**
     * Sets the from property value. The first Report day, `YYYY-MM-DD`
     * @param string|null $value Value to set for the from property.
    */
    public function setFrom(?string $value): void {
        $this->getBackingStore()->set('from', $value);
    }

    /**
     * Sets the received property value. Texts received from people on those days
     * @param int|null $value Value to set for the received property.
    */
    public function setReceived(?int $value): void {
        $this->getBackingStore()->set('received', $value);
    }

    /**
     * Sets the sent property value. Messages sent
     * @param int|null $value Value to set for the sent property.
    */
    public function setSent(?int $value): void {
        $this->getBackingStore()->set('sent', $value);
    }

    /**
     * Sets the subscribed property value. Times a person confirmed a subscription to the Channel, or on Telegram started the bot again. A Contact added without a confirmation and a return to email are not counted here, and are in `reachable`.
     * @param int|null $value Value to set for the subscribed property.
    */
    public function setSubscribed(?int $value): void {
        $this->getBackingStore()->set('subscribed', $value);
    }

    /**
     * Sets the surfaces property value. `sent` by what asked for it
     * @param AnalyticsSurfaces|null $value Value to set for the surfaces property.
    */
    public function setSurfaces(?AnalyticsSurfaces $value): void {
        $this->getBackingStore()->set('surfaces', $value);
    }

    /**
     * Sets the to property value. The last Report day, included
     * @param string|null $value Value to set for the to property.
    */
    public function setTo(?string $value): void {
        $this->getBackingStore()->set('to', $value);
    }

    /**
     * Sets the unconfirmed property value. Messages handed to the provider whose answer never came: in no other figure, never sent again
     * @param int|null $value Value to set for the unconfirmed property.
    */
    public function setUnconfirmed(?int $value): void {
        $this->getBackingStore()->set('unconfirmed', $value);
    }

    /**
     * Sets the undelivered property value. Of the texts sent, those the provider reported undelivered
     * @param int|null $value Value to set for the undelivered property.
    */
    public function setUndelivered(?int $value): void {
        $this->getBackingStore()->set('undelivered', $value);
    }

    /**
     * Sets the undeliveredRate property value. Undelivered ÷ sent (0–1)
     * @param float|null $value Value to set for the undeliveredRate property.
    */
    public function setUndeliveredRate(?float $value): void {
        $this->getBackingStore()->set('undeliveredRate', $value);
    }

    /**
     * Sets the unsubscribed property value. Times a person unsubscribed on the Channel
     * @param int|null $value Value to set for the unsubscribed property.
    */
    public function setUnsubscribed(?int $value): void {
        $this->getBackingStore()->set('unsubscribed', $value);
    }

}
