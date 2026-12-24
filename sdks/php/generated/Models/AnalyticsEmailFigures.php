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
 * Email over some Report days; every figure of its own is of the emails sent on them
*/
class AnalyticsEmailFigures implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AnalyticsEmailFigures and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AnalyticsEmailFigures
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AnalyticsEmailFigures {
        return new AnalyticsEmailFigures();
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
     * Gets the bounced property value. Emails that bounced, confirmation emails included
     * @return int|null
    */
    public function getBounced(): ?int {
        $val = $this->getBackingStore()->get('bounced');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'bounced'");
    }

    /**
     * Gets the clickToOpenRate property value. Clicked ÷ opened (0–1)
     * @return OpenRate|null
    */
    public function getClickToOpenRate(): ?OpenRate {
        $val = $this->getBackingStore()->get('clickToOpenRate');
        if (is_null($val) || $val instanceof OpenRate) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'clickToOpenRate'");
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
     * Gets the complained property value. Emails a person marked as spam, confirmation emails included
     * @return int|null
    */
    public function getComplained(): ?int {
        $val = $this->getBackingStore()->get('complained');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'complained'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'bounced' => fn(ParseNode $n) => $o->setBounced($n->getIntegerValue()),
            'clickToOpenRate' => fn(ParseNode $n) => $o->setClickToOpenRate($n->getObjectValue([OpenRate::class, 'createFromDiscriminatorValue'])),
            'cohort' => fn(ParseNode $n) => $o->setCohort($n->getObjectValue([AnalyticsClickCohort::class, 'createFromDiscriminatorValue'])),
            'complained' => fn(ParseNode $n) => $o->setComplained($n->getIntegerValue()),
            'from' => fn(ParseNode $n) => $o->setFrom($n->getStringValue()),
            'machineOpened' => fn(ParseNode $n) => $o->setMachineOpened($n->getObjectValue([OpenCount::class, 'createFromDiscriminatorValue'])),
            'opened' => fn(ParseNode $n) => $o->setOpened($n->getObjectValue([OpenCount::class, 'createFromDiscriminatorValue'])),
            'openRate' => fn(ParseNode $n) => $o->setOpenRate($n->getObjectValue([OpenRate::class, 'createFromDiscriminatorValue'])),
            'sent' => fn(ParseNode $n) => $o->setSent($n->getIntegerValue()),
            'subscribed' => fn(ParseNode $n) => $o->setSubscribed($n->getIntegerValue()),
            'surfaces' => fn(ParseNode $n) => $o->setSurfaces($n->getObjectValue([AnalyticsSurfaces::class, 'createFromDiscriminatorValue'])),
            'to' => fn(ParseNode $n) => $o->setTo($n->getStringValue()),
            'unconfirmed' => fn(ParseNode $n) => $o->setUnconfirmed($n->getIntegerValue()),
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
     * Gets the machineOpened property value. Tracked emails a machine opened, in no rate
     * @return OpenCount|null
    */
    public function getMachineOpened(): ?OpenCount {
        $val = $this->getBackingStore()->get('machineOpened');
        if (is_null($val) || $val instanceof OpenCount) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'machineOpened'");
    }

    /**
     * Gets the opened property value. Tracked emails a person opened, each once
     * @return OpenCount|null
    */
    public function getOpened(): ?OpenCount {
        $val = $this->getBackingStore()->get('opened');
        if (is_null($val) || $val instanceof OpenCount) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'opened'");
    }

    /**
     * Gets the openRate property value. Opened ÷ tracked (0–1)
     * @return OpenRate|null
    */
    public function getOpenRate(): ?OpenRate {
        $val = $this->getBackingStore()->get('openRate');
        if (is_null($val) || $val instanceof OpenRate) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'openRate'");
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
        $writer->writeIntegerValue('bounced', $this->getBounced());
        $writer->writeObjectValue('clickToOpenRate', $this->getClickToOpenRate());
        $writer->writeObjectValue('cohort', $this->getCohort());
        $writer->writeIntegerValue('complained', $this->getComplained());
        $writer->writeStringValue('from', $this->getFrom());
        $writer->writeObjectValue('machineOpened', $this->getMachineOpened());
        $writer->writeObjectValue('opened', $this->getOpened());
        $writer->writeObjectValue('openRate', $this->getOpenRate());
        $writer->writeIntegerValue('sent', $this->getSent());
        $writer->writeIntegerValue('subscribed', $this->getSubscribed());
        $writer->writeObjectValue('surfaces', $this->getSurfaces());
        $writer->writeStringValue('to', $this->getTo());
        $writer->writeIntegerValue('unconfirmed', $this->getUnconfirmed());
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
     * Sets the bounced property value. Emails that bounced, confirmation emails included
     * @param int|null $value Value to set for the bounced property.
    */
    public function setBounced(?int $value): void {
        $this->getBackingStore()->set('bounced', $value);
    }

    /**
     * Sets the clickToOpenRate property value. Clicked ÷ opened (0–1)
     * @param OpenRate|null $value Value to set for the clickToOpenRate property.
    */
    public function setClickToOpenRate(?OpenRate $value): void {
        $this->getBackingStore()->set('clickToOpenRate', $value);
    }

    /**
     * Sets the cohort property value. The messages a rate is counted over: the Broadcast and Automation messages with Engagement tracking
     * @param AnalyticsClickCohort|null $value Value to set for the cohort property.
    */
    public function setCohort(?AnalyticsClickCohort $value): void {
        $this->getBackingStore()->set('cohort', $value);
    }

    /**
     * Sets the complained property value. Emails a person marked as spam, confirmation emails included
     * @param int|null $value Value to set for the complained property.
    */
    public function setComplained(?int $value): void {
        $this->getBackingStore()->set('complained', $value);
    }

    /**
     * Sets the from property value. The first Report day, `YYYY-MM-DD`
     * @param string|null $value Value to set for the from property.
    */
    public function setFrom(?string $value): void {
        $this->getBackingStore()->set('from', $value);
    }

    /**
     * Sets the machineOpened property value. Tracked emails a machine opened, in no rate
     * @param OpenCount|null $value Value to set for the machineOpened property.
    */
    public function setMachineOpened(?OpenCount $value): void {
        $this->getBackingStore()->set('machineOpened', $value);
    }

    /**
     * Sets the opened property value. Tracked emails a person opened, each once
     * @param OpenCount|null $value Value to set for the opened property.
    */
    public function setOpened(?OpenCount $value): void {
        $this->getBackingStore()->set('opened', $value);
    }

    /**
     * Sets the openRate property value. Opened ÷ tracked (0–1)
     * @param OpenRate|null $value Value to set for the openRate property.
    */
    public function setOpenRate(?OpenRate $value): void {
        $this->getBackingStore()->set('openRate', $value);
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
     * Sets the unsubscribed property value. Times a person unsubscribed on the Channel
     * @param int|null $value Value to set for the unsubscribed property.
    */
    public function setUnsubscribed(?int $value): void {
        $this->getBackingStore()->set('unsubscribed', $value);
    }

}
